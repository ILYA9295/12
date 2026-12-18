#!/usr/bin/env python3
import json
import sys
from pathlib import Path


def main() -> int:
    if len(sys.argv) != 3:
        print("Usage: evaluate-trivy.py <sarif-file> <scanner-outcome>", file=sys.stderr)
        return 2
    report = Path(sys.argv[1])
    outcome = sys.argv[2]
    if not report.is_file():
        print("::error title=Trivy::scanner did not produce a SARIF report")
        return 1
    try:
        document = json.loads(report.read_text(encoding="utf-8"))
    except (OSError, json.JSONDecodeError) as error:
        print(f"::error title=Trivy::invalid SARIF report: {type(error).__name__}")
        return 1

    findings = []
    for run in document.get("runs", []):
        for result in run.get("results", []):
            rule = result.get("ruleId", "UNKNOWN")
            locations = result.get("locations", [])
            uri = "unknown"
            if locations:
                artifact = locations[0].get("physicalLocation", {}).get("artifactLocation", {})
                uri = artifact.get("uri", uri)
            findings.append((rule, uri))

    for rule, uri in findings:
        print(f"::error title=Trivy::{rule} in {uri}")
    if findings:
        print(f"Trivy findings: {len(findings)}")
        return 1
    if outcome != "success":
        print("::error title=Trivy::scanner failed without reportable findings")
        return 1
    print("PASS: no HIGH or CRITICAL Trivy findings")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
