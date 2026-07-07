import json
import os

transcript_path = r"C:\Users\Habiburrahman\.gemini\antigravity\brain\42c7889c-d170-43aa-8fa3-87f6ad3a1261\.system_generated\logs\transcript.jsonl"

if not os.path.exists(transcript_path):
    print("❌ Transcript file not found!")
    exit(1)

print(f"Reading transcript logs from: {transcript_path} ...")

queries_found = []
with open(transcript_path, 'r', encoding='utf-8') as f:
    for idx, line in enumerate(f, 1):
        try:
            step = json.loads(line)
            content = step.get('content', '')
            # If the user sent a massive json block or code snippet, check it
            if "pdpMainInfo" in content or "pdpSecondaryInfo" in content or "query pdp" in content:
                print(f"\n[Match at Line {idx}] Type: {step.get('type')}, Source: {step.get('source')}")
                print(content[:2000]) # print first 2k chars
                print("..." if len(content) > 2000 else "")
                queries_found.append(content)
        except Exception as e:
            pass

print(f"\nScan complete. Found {len(queries_found)} matching segments.")
