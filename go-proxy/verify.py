"""Verify a live 1C query or replay the checks from a saved journal baseline."""
import argparse
import asyncio
import hashlib
import json
import uuid
from pathlib import Path

from mcp import ClientSession
from mcp.client.streamable_http import streamablehttp_client


async def call(url, name, **args):
    async with streamablehttp_client(url) as (reader, writer, _):
        async with ClientSession(reader, writer) as client:
            await client.initialize()
            assert name in {tool.name for tool in (await client.list_tools()).tools}
            reply = await client.call_tool(name, args)
            if reply.isError:
                raise RuntimeError(reply.content)
            value = reply.structuredContent["result"]
            assert value == json.loads(reply.content[0].text)
            return value


async def query(base, channel):
    marker = uuid.uuid4().hex
    reply = await call(base + "?channel=" + channel, "execute_query", query="ВЫБРАТЬ &Метка КАК Ответ", params={"Метка": marker}, include_schema=True)
    assert reply.get("success") and reply["data"] == [{"Ответ": marker}], reply
    assert "Строка" in reply["schema"]["columns"][0]["types"], reply
    print(json.dumps(dict(channel=channel, marker=marker, response=reply["data"], column_type="Строка"), ensure_ascii=False))


async def journal_check(base, directory, source=None):
    fixture = json.loads((directory / "verification.json").read_text(encoding="utf-8"))
    url = base + "?channel=core-http"
    source = source or (Path(fixture["source"]) if fixture.get("source") else None)
    if source and hashlib.sha256(source.read_bytes()).hexdigest() != fixture["source_sha256"]:
        raise ValueError("Source differs from saved baseline")
    previous = fixture["previous"]
    for entry in previous:
        old = entry["snapshot"]
        actual = await call(base + "?channel=" + entry["channel"], "get_operation", operation_id=old["operation_id"])
        assert all(actual[k] == v for k, v in old.items()), (entry["channel"], old["operation_id"])
    for state, (key, ident) in fixture["samples"].items():
        status = await call(url, "get_operation", operation_id=ident)
        repeated = await call(url, "execute_code_operation", request_id=key, **fixture["params"])
        assert status == repeated and status["operation_id"] == ident
        if state == "done":
            assert status["status"] == "succeeded" and status["result"]["data"] == "контроль"
        else:
            assert status["status"] == "unknown" and status["error"] == "executor_restarted"
    key, ident = fixture["samples"]["done"]
    conflict = await call(url, "execute_code_operation", request_id=key, code="different")
    assert conflict["error"] == "request_conflict"
    unknown = await call(base+"?channel=core-file", "get_operation", operation_id=ident)
    assert unknown["error"] == "operation_not_found"
    print(f"Matched {len(fixture['previous'])} original snapshots, four repeated IDs, conflict and channel isolation.")


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("mode", choices=["query","journal"])
    parser.add_argument("--url", default="http://127.0.0.1:33604/mcp")
    parser.add_argument("--channel", default="core-http")
    parser.add_argument("--directory", type=Path)
    parser.add_argument("--source", type=Path)
    args = parser.parse_args()
    if args.mode == "journal":
        if args.directory is None:
            parser.error("--directory is required for journal")
        asyncio.run(journal_check(args.url, args.directory,args.source))
    else:
        asyncio.run(query(args.url, args.channel))
