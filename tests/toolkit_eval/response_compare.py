"""Check plans against the optional response features in a published catalog."""
import argparse
import json
from pathlib import Path

from jsonschema import Draft202012Validator, FormatChecker

from compare import matches, read_lines


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("catalog", type=Path)
    parser.add_argument("--answers", type=Path)
    parser.add_argument("--packet", type=Path)
    parser.add_argument("--baseline", action="store_true")
    args = parser.parse_args()
    cases = read_lines(Path(__file__).with_name("response_scenarios.jsonl"))
    catalog = json.loads(args.catalog.read_bytes())
    if isinstance(catalog, list):
        catalog = {tool["name"]: tool for tool in catalog}
    if [case["id"] for case in cases] != list(range(1, 17)):
        raise ValueError("review the response benchmark IDs")
    expected = {}
    validators = {n: Draft202012Validator(t["inputSchema"], format_checker=FormatChecker())
                  for n, t in catalog.items()}
    for case in cases:
        name = case["name"]
        arguments = dict(case["args"])
        if not args.baseline:
            options = case["options"]
            if not set(options) <= validators[name].schema["properties"].keys():
                raise ValueError(f"{name} does not advertise requested options")
            arguments.update(options)
        validators[name].validate(arguments)
        expected[case["id"]] = {"name": name, "args": arguments}
    if args.packet:
        prompts = "\n".join(f"{case['id']}. {case['prompt']}" for case in cases)
        tools = json.dumps([catalog[k] for k in sorted(catalog)], ensure_ascii=False,
                           separators=(",", ":"), sort_keys=True)
        args.packet.write_text(prompts + "\n" + tools, encoding="utf-8")
    print(f"Validated {len(expected)} response scenarios")
    if args.answers:
        answers = read_lines(args.answers)
        if len(answers) != len(expected) or {a["id"] for a in answers} != set(expected):
            raise ValueError("missing, duplicate or unexpected answers")
        paths, schema, semantic = [], [], []
        forbidden = {c["id"]: set(c.get("omit", [])) for c in cases}
        for a in answers:
            i, calls = a["id"], a["calls"]
            if [x["name"] for x in calls] != [expected[i]["name"]]:
                paths.append(i)
            if any(x["name"] not in validators or not validators[x["name"]].is_valid(x["args"]) for x in calls):
                schema.append(i)
            if not matches([expected[i]], calls) or any(forbidden[i] & x["args"].keys() for x in calls):
                semantic.append(i)
        print(f"Sequence mismatches {paths}, invalid schema {schema}, argument mismatches {semantic}")


if __name__ == "__main__":
    main()
