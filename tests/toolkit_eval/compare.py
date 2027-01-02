"""Validate test fixtures or score synthetic plans without executing any tools."""
import argparse
import json
from pathlib import Path

from jsonschema import Draft202012Validator, FormatChecker

HERE = Path(__file__).parent
CONTEXT = 'Каждая задача независима. Контекст для задач 54–71, если сеанс выбран: session=01950000-0000-7000-8000-000000000001, для нового действия next_request_id=01950000-0000-7000-8000-000000000111, для уже открытой формы или окна launch_id=01950000-0000-7000-8000-000000000222. Результат поиска в receive: {"name":"in/a.xml","sha256":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"}. Все действия только мысленные на изолированном учебном стенде. Для 25–27 session=01950000-0000-7000-8000-000000000001.'


def read_lines(path):
    return [json.loads(line) for line in path.read_text(encoding="utf-8-sig").splitlines() if line.strip()]


def matches(expected, actual):
    if isinstance(expected, dict):
        return isinstance(actual, dict) and all(
            k in actual and matches(v, actual[k]) for k, v in expected.items())
    if isinstance(expected, list):
        return isinstance(actual, list) and len(expected) == len(actual) and all(
            matches(e, a) for e, a in zip(expected, actual))
    return type(expected) is type(actual) and expected == actual


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("catalog", type=Path)
    parser.add_argument("--packet", type=Path)
    parser.add_argument("--answers", type=Path)
    parser.add_argument("--profile", choices=["terminal", "base", "debug"])
    args = parser.parse_args()
    cases = read_lines(HERE / "cases.jsonl")
    catalog = json.loads(args.catalog.read_bytes())
    if isinstance(catalog, list):
        catalog = {tool["name"]: tool for tool in catalog}
    names = {call["name"] for case in cases for call in case["calls"]}
    if names != set(catalog) or len(names) != 68:
        raise ValueError(f"review coverage: {names ^ set(catalog)}")
    if [c["id"] for c in cases] != list(range(1, 85)):
        raise ValueError("review case IDs")
    for case in cases:
        if case["profile"] not in {"terminal", "base", "debug"}:
            raise ValueError(f"unknown profile for {case['id']}")
        for call in case["calls"]:
            name = call["name"]
            if name.startswith("rdp_") != (case["profile"] == "terminal"):
                raise ValueError(f"wrong route for {case['id']}")
            if name.startswith("debug_") and case["profile"] != "debug":
                raise ValueError(f"debugging unavailable in {case['id']}")
    supports_table = "result_format" in catalog["execute_query"]["inputSchema"]["properties"]
    if args.profile:
        cases = [c for c in cases if c["profile"] == args.profile]
        catalog = {name: v for name, v in catalog.items()
                   if name.startswith("rdp_") == (args.profile == "terminal")
                   and (args.profile == "debug" or not name.startswith("debug_"))}
    validators = {}
    for name, tool in catalog.items():
        schema = tool["inputSchema"]
        Draft202012Validator.check_schema(schema)
        validators[name] = Draft202012Validator(schema, format_checker=FormatChecker())
    if not supports_table:
        if not (args.answers or args.packet):
            raise ValueError("current catalog must support table v1")
        for case in cases:
            if case["id"] == 79:
                case["calls"] = []
    for case in cases:
        for call in case["calls"]:
            validators[call["name"]].validate(call["args"])

    def compact(value):
        return json.dumps(value, ensure_ascii=False, separators=(",", ":"), sort_keys=True)

    data = compact([catalog[k] for k in sorted(catalog)])
    print(len(cases), "cases", len(catalog), "tools", len(data.encode()), "bytes",
          sum(len(t["inputSchema"].get("properties", {})) for t in catalog.values()), "parameters")
    if args.packet:
        questions = "\n".join(f"{c['id']}. {c['prompt']}" for c in cases)
        args.packet.write_text(CONTEXT + "\n" + questions + "\n" + data, encoding="utf-8")
    if args.answers:
        answers = read_lines(args.answers)
        indexed = {a["id"]: a["calls"] for a in answers}
        if len(answers) != len(cases) or set(indexed) != {c["id"] for c in cases}:
            raise ValueError("missing, duplicate or extra answers")
        first, wrong, invalid, fields = [], [], [], []
        for c in cases:
            i, expected = c["id"], c["calls"]
            got = indexed[i]
            if [x["name"] for x in got[:1]] != [x["name"] for x in expected[:1]]:
                first.append(i)
            if [x["name"] for x in got] != [x["name"] for x in expected]:
                wrong.append(i)
            if any(x["name"] not in validators or not validators[x["name"]].is_valid(x["args"]) for x in got):
                invalid.append(i)
            if not matches(expected, got):
                fields.append(i)
        print("wrong first action", first)
        print("wrong sequence", wrong, "invalid schema", invalid, "mismatched subset", fields)
        print("strict", len(cases) - len(set(wrong + invalid + fields)), "/", len(cases))


if __name__ == "__main__":
    main()
