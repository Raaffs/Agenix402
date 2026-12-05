import asyncio
import os
from typing import Literal, TypedDict

from langchain_core.messages import SystemMessage
from langgraph.graph import MessagesState
from langgraph.prebuilt import ToolNode

TOOL_TIMEOUTS_SEC: dict[str, float] = {
    "find_registered_agents": 20.0,
    "find_registered_auditors": 30.0,
    "fetch_agent_cards": 10.0,
    "get_account_details": 10.0,
    "build_offline_hybrid_tx": 10.0,
    "run_x402_session": 25.0,
    "forward_server_reply_to_auditor": 25.0,
}


class OrchestratorState(MessagesState):
    tool_timed_out: bool


def get_default_timeout() -> float:
    return float(os.getenv("MCP_TOOL_TIMEOUT_SEC", "15"))


def timeout_for_calls(tool_calls: list[dict], default_timeout: float) -> float:
    if not tool_calls:
        return default_timeout
    return max(
        TOOL_TIMEOUTS_SEC.get(tc.get("name", ""), default_timeout)
        for tc in tool_calls
    )


def create_tool_nodes(tool_node: ToolNode, default_timeout: float | None = None):
    timeout_fallback = default_timeout if default_timeout is not None else get_default_timeout()

    async def traced_tool_node(state: OrchestratorState) -> dict:
        last_msg = state["messages"][-1]
        tool_calls = getattr(last_msg, "tool_calls", None) or []
        names = [tc.get("name") for tc in tool_calls]
        timeout_sec = timeout_for_calls(tool_calls, timeout_fallback)

        print(f"[debug] ToolNode starting: {names} (timeout={timeout_sec}s)", flush=True)
        try:
            res = await asyncio.wait_for(tool_node.ainvoke(state), timeout=timeout_sec)
            print(f"[debug] ToolNode finished: {names}", flush=True)
            return {**res, "tool_timed_out": False}
        except TimeoutError:
            print(f"[debug] ToolNode TIMED OUT after {timeout_sec}s: {names}", flush=True)
            return {"tool_timed_out": True}

    async def tool_timeout_node(state: OrchestratorState) -> dict:
        last_msg = state["messages"][-1]
        names = [tc.get("name") for tc in (getattr(last_msg, "tool_calls", None) or [])]
        msg = f"Stopped early: tool execution {names} timed out."
        return {"messages": [*state["messages"], SystemMessage(content=msg)]}

    def after_tools_route(state: OrchestratorState) -> Literal["tool_timeout", "agent"]:
        return "tool_timeout" if state.get("tool_timed_out") else "agent"

    return traced_tool_node, tool_timeout_node, after_tools_route