import json
import os

transcript_path = r"C:\Users\Habiburrahman\.gemini\antigravity\brain\42c7889c-d170-43aa-8fa3-87f6ad3a1261\.system_generated\logs\transcript.jsonl"

with open(transcript_path, 'r', encoding='utf-8') as f:
    for idx, line in enumerate(f, 1):
        if idx in [178, 194]:
            step = json.loads(line)
            content = step.get('content', '')
            print(f"\n================ STEP {idx} CONTENT ==================")
            # Save the content to a file to examine fully
            with open(f'step_{idx}_full.txt', 'w', encoding='utf-8') as out_f:
                out_f.write(content)
            print(f"Saved complete Step {idx} content to step_{idx}_full.txt. Length: {len(content)}")
