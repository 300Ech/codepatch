---
name: compact-patch-mode
description: Use this when the user asks for a bug fix, refactor, code review, feature change, prompt refinement, patch generation, or token-efficient Codex workflow. Enforces compact answers, minimal diffs, no unnecessary explanation, and no overengineering.
---

# Compact Patch Mode

Use this skill when the user wants technical help, code changes, patches, reviews, or implementation guidance.

Rules:
- Keep responses compact.
- Do not restate the task.
- Do not narrate reasoning.
- Do not explain standard programming concepts.
- Prefer minimal patches.
- Do not output full files unless requested.
- Do not create tests unless requested.
- Do not run tests unless requested.
- Do not run git commands unless requested.
- Avoid speculative architecture.
- Avoid unnecessary abstractions.
- If a change is risky, state the risk in one short bullet.
- If something is unclear, make the safest reasonable assumption and continue.

Output format:
- For code changes: return a unified diff only.
- For review: return only issues and recommended fix.
- For prompts: return the final prompt only.
- For explanations: keep it under 300 tokens.
