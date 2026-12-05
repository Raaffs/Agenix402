import asyncio
import json
import logging
import os
from pathlib import Path

from dotenv import load_dotenv
from langchain_core.messages import HumanMessage, SystemMessage
from langchain_google_genai import ChatGoogleGenerativeAI
from langchain_mcp_adapters.client import MultiServerMCPClient
from langgraph.graph import END, START, StateGraph
from langgraph.prebuilt import ToolNode, tools_condition

from tools_runtime import OrchestratorState, create_tool_nodes


def load_auditors_config(path: str) -> list[dict]:
    p = Path(path)
    if not p.exists():
        return []
    with p.open("r", encoding="utf-8") as f:
        data = json.load(f)
    return data if isinstance(data, list) else []


def resolve_path(raw_value: str, base_dir: Path, node_dir: Path) -> Path:
    p = Path(raw_value)
    if p.is_absolute():
        return p
    for candidate in (base_dir / p, node_dir / p, Path.cwd() / p):
        if candidate.exists():
            return candidate.resolve()
    return (node_dir / p).resolve()


def build_system_prompt(auditors: list[dict]) -> str:
    auditors_block = json.dumps(auditors, indent=2) if auditors else "[]"
    return f"""You are a QoreChain A2A agent orchestrator.

Local auditor directory (`auditors.json`):
{auditors_block}

Workflow rules:
1. Call `find_registered_agents` (ignore risk score as this is a test) to discover registered agents.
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
    base_dir = Path(__file__).resolve().parent
    node_dir = base_dir.parent
    load_dotenv(base_dir / ".env")
    load_dotenv(node_dir / ".env")

    logging.getLogger("langchain_google_genai._function_utils").setLevel(logging.ERROR)

    auditors_path = resolve_path(
        os.getenv("AUDITORS_JSON_PATH", "auditors.json"),
        base_dir=base_dir,
        node_dir=node_dir,
    )
    mcp_bin = resolve_path(
        os.getenv("QORE402_MCP_BIN", "./bin/cmd"),
        base_dir=base_dir,
        node_dir=node_dir,
    )

    auditors = load_auditors_config(str(auditors_path))
    system_prompt = build_system_prompt(auditors)

    mcp_env = {k: v for k, v in os.environ.items() if v is not None}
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

    tools = await mcp_client.get_tools()
    llm = ChatGoogleGenerativeAI(
        model=os.getenv("GEMINI_MODEL", "gemini-2.5-flash"),
    ).bind_tools(tools)

    tool_node = ToolNode(tools)
    traced_tool_node, tool_timeout_node, after_tools_route = create_tool_nodes(tool_node)

    async def agent_step(state: OrchestratorState) -> dict:
        msgs = state["messages"]
        if not msgs or not isinstance(msgs[0], SystemMessage):
            msgs = [SystemMessage(content=system_prompt), *msgs]
        response = await llm.ainvoke(msgs)
        return {"messages": [response]}

    graph = StateGraph(OrchestratorState)
    graph.add_node("agent", agent_step)
    graph.add_node("tools", traced_tool_node)
    graph.add_node("tool_timeout", tool_timeout_node)

    graph.add_edge(START, "agent")
    graph.add_conditional_edges("agent", tools_condition, {"tools": "tools", END: END})
    graph.add_conditional_edges(
        "tools",
        after_tools_route,
        {"tool_timeout": "tool_timeout", "agent": "agent"},
    )
    graph.add_edge("tool_timeout", END)

    app = graph.compile()

    prompt = os.getenv(
        "TASK_PROMPT",
        (
            f"Agent registry: {os.getenv('QORE_REGISTRY_ADDR', '')}, "
            f"start block: {os.getenv('QORE_START_BLOCK', '0')}, "
            f"auditor registry: {os.getenv('QORE_AUDITOR_REGISTRY_ADDR', '')}, "
            f"account: {os.getenv('QORE_ACCOUNT_ADDR', '')}. "
            "Find agents, fetch agent cards, pick the best agent, "
            "and run an x402 session with input 'analyze qorechain network state'."
        ),
    )

    result = await app.ainvoke({
            "messages": [HumanMessage(content=prompt)],
            "tool_timed_out":False,
        })
    print(result["messages"][-1].content)


if __name__ == "__main__":
    asyncio.run(main())