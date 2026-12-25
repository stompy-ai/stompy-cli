"""Regenerate cmd/testdata/openapi-fields.json from server_hosted.api_app.openapi() on stdin."""
import json
import sys

schema = json.load(sys.stdin)


def fields(node):
    if "$ref" in node:
        return fields(schema["components"]["schemas"][node["$ref"].split("/")[-1]])
    result = set(node.get("properties", {}))
    for union in ("anyOf", "allOf", "oneOf"):
        for member in node.get(union, []):
            result.update(fields(member))
    return result


contract = {}
for path, operations in schema["paths"].items():
    for method, op in operations.items():
        query = [p["name"] for p in op.get("parameters", []) if p["in"] == "query"]
        body = set()
        for media in op.get("requestBody", {}).get("content", {}).values():
            body.update(fields(media["schema"]))
        contract[f"{method.upper()} {path}"] = {"query": sorted(query), "body": sorted(body)}
print("{")
print(",\n".join(f"  {json.dumps(key)}: {json.dumps(contract[key])}" for key in sorted(contract)))
print("}")
