import json
import os

transcript_path = r"C:\Users\Habiburrahman\.gemini\antigravity\brain\42c7889c-d170-43aa-8fa3-87f6ad3a1261\.system_generated\logs\transcript.jsonl"

if not os.path.exists(transcript_path):
    print("❌ Transcript file not found!")
    exit(1)

print(f"Scanning transcript logs from the beginning...")

matches = []
with open(transcript_path, 'r', encoding='utf-8') as f:
    for idx, line in enumerate(f, 1):
        try:
            step = json.loads(line)
            # We want to check steps in the first 100 steps
            if idx > 150:
                continue
            content = step.get('content', '')
            if "pdpMainInfo" in content or "pdpSecondaryInfo" in content or "query" in content or "GQL_URL" in content:
                print(f"\n[Step {idx}] Type: {step.get('type')}, Source: {step.get('source')}")
                # Print a bit more content
                print(content[:3000])
                print("..." if len(content) > 3000 else "")
                matches.append((idx, content))
        except Exception as e:
            pass

print(f"\nScan complete. Found {len(matches)} early matches.")
