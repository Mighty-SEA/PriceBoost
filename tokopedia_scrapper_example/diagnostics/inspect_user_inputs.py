import json
import os

transcript_path = r"C:\Users\Habiburrahman\.gemini\antigravity\brain\42c7889c-d170-43aa-8fa3-87f6ad3a1261\.system_generated\logs\transcript.jsonl"

if not os.path.exists(transcript_path):
    print("❌ Transcript file not found!")
    exit(1)

print("Scanning transcript logs for USER_INPUT...")

with open(transcript_path, 'r', encoding='utf-8') as f:
    for idx, line in enumerate(f, 1):
        try:
            step = json.loads(line)
            # Find USER_INPUT steps
            if step.get('type') == 'USER_INPUT' or step.get('source') == 'USER_EXPLICIT':
                content = step.get('content', '')
                if "pdpMainInfo" in content or "pdpSecondaryInfo" in content or "wishlistCount" in content:
                    print(f"\n[USER INPUT at Step {idx}]")
                    # Find keys or fields in the JSON block
                    print(content[:1500])
                    print("..." if len(content) > 1500 else "")
        except Exception as e:
            pass
