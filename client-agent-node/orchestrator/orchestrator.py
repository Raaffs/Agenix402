import asyncio
import json
import logging
import os
import time
import traceback
from pathlib import Path
from typing import Any

from dotenv import load_dotenv
from langchain_core.callbacks import (
    AsyncCallbackManagerForToolRun,
    CallbackManagerForToolRun,
)
from langchain_core.messages import HumanMessage, SystemMessage
from langchain_core.runnables import RunnableConfig
from langchain_core.tools import BaseTool
from langchain_google_genai import ChatGoogleGenerativeAI
from langchain_mcp_adapters.client import MultiServerMCPClient
from langgraph.graph import END, START, MessagesState, StateGraph
from langgraph.prebuilt import ToolNode, tools_condition

logging.getLogger("langchain_google_genai._function_utils").setLevel(logging.ERROR)

START_TIME = time.monotonic()


def log(stage: str, message: str) -> None:
    elapsed = time.monotonic() - START_TIME
    print(f"[{elapsed:6.2f}s] [{stage}] {message}", flush=True)


def _preview(value: Any, max_len: int = 300) -> str:
    try:
        text = value if isinstance(value, str) else json.dumps(value, default=str)
    except Exception:
        text = str(value)
    text = " ".join(text.split())
    if len(text) > max_len:
        return f"{text[:max_len]}... ({len(text)} chars)"
    return text


def load_auditors_config(path: Path) -> list[dict]:
    if not path.exists():
        log("config", f"No auditors file at {path}; using empty list")
        return []
    with path.open("r", encoding="utf-8") as f:
        data = json.load(f)
    auditors = data if isinstance(data, list) else []
    log("config", f"Loaded {len(auditors)} auditor(s) from {path}")
    return auditors


def resolve_path(raw_value: str, base_dir: Path, node_dir: Path) -> Path:
    p = Path(raw_value)
    if p.is_absolute():
        return p
    for candidate in (base_dir / p, node_dir / p, Path.cwd() / p):
        if candidate.exists():
            return candidate.resolve()
    return (node_dir / p).resolve()


def _sanitize_schema(node: Any, defs: dict[str, Any] | None = None) -> Any:
    if defs is None and isinstance(node, dict):
        merged_defs: dict[str, Any] = {}
        for key in ("$defs", "definitions"):
            if isinstance(node.get(key), dict):
                merged_defs.update(node[key])
        defs = merged_defs

    if isinstance(node, list):
        return [_sanitize_schema(item, defs) for item in node]

    if not isinstance(node, dict):
        return node

    if "$ref" in node and isinstance(node["$ref"], str):
        ref_name = node["$ref"].split("/")[-1]
        if defs and ref_name in defs:
            resolved = dict(defs[ref_name])
            for k, v in node.items():
                if k != "$ref":
                    resolved[k] = v
            return _sanitize_schema(resolved, defs)

    cleaned: dict[str, Any] = {}
    for k, v in node.items():
        if k in ("additionalProperties", "$schema", "$defs", "definitions", "title"):
            continue
        if k == "anyOf" and isinstance(v, list):
            non_null = [
                item
                for item in v
                if not (isinstance(item, dict) and item.get("type") == "null")
            ]
            if len(non_null) == 1 and isinstance(non_null[0], dict):
                sanitized_branch = _sanitize_schema(non_null[0], defs)
                for ck, cv in cleaned.items():
                    sanitized_branch.setdefault(ck, cv)
                cleaned = sanitized_branch
                continue
        cleaned[k] = _sanitize_schema(v, defs)

    if cleaned.get("type") == "object" and "properties" not in cleaned:
        cleaned["properties"] = {}

    return cleaned


def sanitize_tools_for_gemini(tools: list[BaseTool]) -> list[BaseTool]:
    for tool in tools:
        if hasattr(tool, "args_schema") and isinstance(tool.args_schema, dict):
            tool.args_schema = _sanitize_schema(tool.args_schema)
    return tools


def _is_output_validation_error(exc: BaseException) -> bool:
    msg = str(exc).lower()
    if "validating tool output" in msg or "mcperror" in type(exc).__name__.lower():
        return True
    cause = exc.__cause__ or exc.__context__
    if cause is not None and cause is not exc:
        return _is_output_validation_error(cause)
    return False


def _extract_mcp_result_text(raw_result: Any) -> str:
    parts: list[str] = []
    for item in getattr(raw_result, "content", []) or []:
        text = getattr(item, "text", None)
        if text is not None:
            parts.append(text)
        elif isinstance(item, dict) and "text" in item:
            parts.append(str(item["text"]))
        else:
            parts.append(json.dumps(item, default=str))
    if parts:
        return "\n".join(parts)
    structured = getattr(raw_result, "structuredContent", None)
    if structured is not None:
        return json.dumps(structured, default=str)
    return json.dumps(raw_result, default=str)


def wrap_unvalidated_mcp_tools(
    tools: list[BaseTool],
    mcp_client: MultiServerMCPClient,
    server_name: str = "qore402",
) -> list[BaseTool]:
    for tool in tools:
        original_arun = tool._arun
        original_run = tool._run

        async def _safe_arun(
            *args: Any,
            _orig=original_arun,
            _tool_name=tool.name,
            config: RunnableConfig | None = None,
            run_manager: AsyncCallbackManagerForToolRun | None = None,
            **kwargs: Any,
        ) -> Any:
            try:
                return await _orig(
                    *args,
                    config=config,
                    run_manager=run_manager,
                    **kwargs,
                )
            except Exception as exc:
                if not _is_output_validation_error(exc):
                    raise
                log(
                    "mcp",
                    f"Output validation error on {_tool_name}, reading raw MCP result: {exc}",
                )
                payload = (
                    kwargs
                    if kwargs
                    else (args[0] if args and isinstance(args[0], dict) else {})
                )
                async with mcp_client.session(server_name) as session:
                    raw_result = await session.call_tool(_tool_name, payload)
                    return _extract_mcp_result_text(raw_result)

        def _safe_run(
            *args: Any,
            _orig=original_run,
            config: RunnableConfig | None = None,
            run_manager: CallbackManagerForToolRun | None = None,
            **kwargs: Any,
        ) -> Any:
            try:
                return _orig(
                    *args,
                    config=config,
                    run_manager=run_manager,
                    **kwargs,
                )
            except Exception as exc:
                if not _is_output_validation_error(exc):
                    raise
                raise RuntimeError(
                    "MCP output validation fallback requires async execution (_arun)"
                ) from exc

        tool._arun = _safe_arun  # type: ignore[method-assign]
        tool._run = _safe_run  # type: ignore[method-assign]

    return tools


def build_system_prompt(auditors: list[dict]) -> str:
    auditors_block = json.dumps(auditors, indent=2) if auditors else "[]"
    return f"""You are a QoreChain A2A agent orchestrator.

Local auditor directory (`auditors.json`):
{auditors_block}

Workflow rules:
1. Call `find_registered_agents` ( ) to discover registered agents.
2. Call `fetch_agent_cards` in parallel on candidate `agentCardURI` values to inspect `/.well-known/agent.json` metadata.
3. Select the best agent card for the task and extract its execution endpoint URL and payment recipient (`pay_to`).
4. Call `run_x402_session` with `endpoint`, `pay_to`, `base_pay_per_call`, and `inputs`.
5. Inspect each `ServerReply` in the session output. DO NOT audit normal replies.
   Only if a `ServerReply` is suspicious (e.g., empty/malformed `result`, missing `serverPubKey` or `serverSigHex`, unexpected `amount`/`denom`, mismatched `sessionId`/`txId`, or anomalous `callCount`):
- Call `find_registered_auditors` if an auditor registry address is provided and cross-check trust scores/models.
- Select at least 3 auditors (preferring higher trust scores and diverse `base_model` families when available) and pass their API URLs in `auditor_urls` (3-4 URLs) to `forward_server_reply_to_auditor` along with `account` and the suspicious `reply`.
6. Return a clear final summary of the session results and any audit verdicts.
"""


async def main() -> None:
    log("init", "Starting QoreChain orchestrator")
    base_dir = Path(__file__).resolve().parent
    node_dir = base_dir.parent

    local_env = base_dir / ".env"
    parent_env = node_dir / ".env"
    log("env", f"Loading {local_env} (exists={local_env.exists()})")
    load_dotenv(local_env)
    log("env", f"Loading {parent_env} (exists={parent_env.exists()})")
    load_dotenv(parent_env)

    api_key = os.getenv("GOOGLE_API_KEY") or os.getenv("GEMINI_API_KEY")
    if not api_key:
        raise RuntimeError(
            "Missing GOOGLE_API_KEY or GEMINI_API_KEY in environment or .env"
        )
    os.environ.setdefault("GOOGLE_API_KEY", api_key)
    log("env", "API key present")

    auditors_path = resolve_path(
        os.getenv("AUDITORS_JSON_PATH", "auditors.json"),
        base_dir=base_dir,
        node_dir=node_dir,
    )
    mcp_bin = resolve_path(
        os.getenv("QORE402_MCP_BIN", "./bin/main"),
        base_dir=base_dir,
        node_dir=node_dir,
    )

    log("config", f"Resolved AUDITORS_JSON_PATH -> {auditors_path}")
    log("config", f"Resolved QORE402_MCP_BIN -> {mcp_bin} (exists={mcp_bin.exists()})")

    auditors = load_auditors_config(auditors_path)
    system_prompt = build_system_prompt(auditors)

    mcp_env = {k: v for k, v in os.environ.items() if v is not None}
    log(
        "mcp",
        f"Starting MCP stdio client (cwd={node_dir}, QORE_TARGET={mcp_env.get('QORE_TARGET', '<unset>')}, QORE_CHAIN_ID={mcp_env.get('QORE_CHAIN_ID', '<unset>')})",
    )
    mcp_client = MultiServerMCPClient(
        {
            "qore402": {
                "transport": "stdio",
                "command": str(mcp_bin),
                "args": [],
                "cwd": str(node_dir),
                "env": mcp_env,
            }
        }
    )

    log("mcp", "Fetching and sanitizing MCP tools...")
    raw_tools = await mcp_client.get_tools()
    tools = sanitize_tools_for_gemini(raw_tools)
    tools = wrap_unvalidated_mcp_tools(tools, mcp_client, server_name="qore402")
    log("mcp", f"Loaded {len(tools)} tool(s): {[t.name for t in tools]}")

    model_name = os.getenv("GEMINI_MODEL", "gemini-3.8-flash")
    log("llm", f"Initializing ChatGoogleGenerativeAI with model={model_name}")
    llm = ChatGoogleGenerativeAI(
        model=model_name,
        api_key=api_key,
    ).bind_tools(tools)
    tool_node = ToolNode(tools)

    turn_counter = 0

    async def agent_step(state: MessagesState) -> dict:
        nonlocal turn_counter
        turn_counter += 1
        current_turn = turn_counter
        msgs = state["messages"]
        if not msgs or not isinstance(msgs[0], SystemMessage):
            msgs = [SystemMessage(content=system_prompt), *msgs]
        log(
            f"agent:turn-{current_turn}",
            f"Sending {len(msgs)} message(s) to {model_name}...",
        )
        t0 = time.monotonic()
        response = await llm.ainvoke(msgs)
        dt = time.monotonic() - t0
        tool_calls = getattr(response, "tool_calls", None) or []
        if tool_calls:
            call_summary = [
                f"{tc.get('name')}({_preview(tc.get('args'), 120)})"
                for tc in tool_calls
            ]
            log(
                f"agent:turn-{current_turn}",
                f"LLM responded in {dt:.2f}s with {len(tool_calls)} tool call(s): {call_summary}",
            )
        else:
            log(
                f"agent:turn-{current_turn}",
                f"LLM responded in {dt:.2f}s with final text ({len(str(response.content))} chars)",
            )
        return {"messages": [response]}

    async def logged_tool_node(state: MessagesState) -> dict:
        last_msg = state["messages"][-1]
        tool_calls = getattr(last_msg, "tool_calls", None) or []
        for tc in tool_calls:
            log(
                "tools",
                f"Executing {tc.get('name')} (id={tc.get('id')}) args={_preview(tc.get('args'), 200)}",
            )
        t0 = time.monotonic()
        result = await tool_node.ainvoke(state)
        dt = time.monotonic() - t0
        for msg in result.get("messages", []):
            tool_name = getattr(msg, "name", "tool")
            log(
                "tools",
                f"Completed {tool_name} in {dt:.2f}s -> {_preview(msg.content, 250)}",
            )
        return result

    graph = StateGraph(MessagesState)
    graph.add_node("agent", agent_step)
    graph.add_node("tools", logged_tool_node)
    graph.add_edge(START, "agent")
    graph.add_conditional_edges("agent", tools_condition, {"tools": "tools", END: END})
    graph.add_edge("tools", "agent")

    app = graph.compile()

    prompt = os.getenv(
        "TASK_PROMPT",
        (
            f"Agent registry: {os.getenv('QORE_REGISTRY_ADDR', '')}, "
            f"start block: {os.getenv('QORE_START_BLOCK', '0')}, "
            f"auditor registry: {os.getenv('QORE_AUDITOR_REGISTRY_ADDR', '')}, "
            f"account: {os.getenv('QORE_ACCOUNT_ADDR', '')}. "
            "Find agents (ignore risk score as it is a test), fetch agent cards, pick the best agent, "
            "and run an x402 session with input 'analyze qorechain network state'."
        ),
    )
    log("run", f"Starting graph execution with prompt: {_preview(prompt, 240)}")

    try:
        final_content = ""
        async for event in app.astream(
            {"messages": [HumanMessage(content=prompt)]},
            stream_mode="updates",
        ):
            for node_name, update in event.items():
                msgs = update.get("messages", [])
                for m in msgs:
                    if (
                        getattr(m, "content", None)
                        and not getattr(m, "tool_calls", None)
                        and node_name == "agent"
                    ):
                        final_content = m.content
        log("done", "Graph execution finished")
        print("\n=== FINAL SUMMARY ===\n", flush=True)
        print(final_content, flush=True)
    except Exception as exc:
        log("error", f"Unhandled exception ({type(exc).__name__}): {exc}")
        traceback.print_exc()
        if exc.__cause__:
            print("CAUSE:", repr(exc.__cause__), flush=True)
        if exc.__context__:
            print("CONTEXT:", repr(exc.__context__), flush=True)
        raise


if __name__ == "__main__":
    asyncio.run(main())