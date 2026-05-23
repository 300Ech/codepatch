# codepatch-skill

`codepatch-skill` is a portable instruction package for AI coding assistants.

It teaches an AI to use the codepatch workflow: generate reviewable unified git diffs first, save them as patch files when possible, and only apply them with `codepatch` when the user explicitly asks.

It is provider-agnostic and can be pasted or adapted into ChatGPT, Gemini, Claude, Codex, Cursor, Copilot Chat, or any assistant that supports custom instructions, rules, skills, or project prompts.

## Why This Exists

Many coding assistants edit files directly by default. That is fast, but it can make changes harder to review, replay, or safely apply across tools.

This skill changes the default behavior:

- generate a patch first
- keep edits reviewable
- avoid hidden file modifications
- avoid provider lock-in
- let `codepatch` validate and apply patches safely

This is not an autonomous coding agent. It does not loop, retry, commit, reset, or call an AI provider. It is a local-first workflow for controlled patch generation.

## Files

```text
codepatch-skill/
  README.md
  skill.txt
  intent-router.txt
  patch-generation-rules.txt
  investigation-rules.txt
  examples/
    simple-change-request.txt
    investigation-request.txt
    patch-request.txt
    apply-request.txt
    verify-request.txt
    generated.patch
  scripts/
    apply-patch.sh
```

## How To Use With Any AI

Paste `skill.txt` into the assistant's custom instructions, project rules, system prompt, or skill definition.

When the user says "Use codepatch workflow", the assistant should route the request through `intent-router.txt`.

When the task is about generating code changes, also provide `patch-generation-rules.txt`.

When the task is investigative, also provide `investigation-rules.txt`.

## Install In Codex

Codex native skills require a `SKILL.md` file. This package is portable, so `skill.txt` is the main instruction file. To install it as a Codex skill, create a small wrapper:

```bash
mkdir -p ~/.codex/skills/codepatch-skill
cp -R codepatch-skill/* ~/.codex/skills/codepatch-skill/
cat > ~/.codex/skills/codepatch-skill/SKILL.md <<'EOF'
---
name: codepatch-skill
description: Use when the user asks for source-code changes but wants the AI to generate reviewable unified git diffs instead of directly editing files. Also use for investigation-first bug analysis with codepatch.
---

# codepatch-skill

Follow the codepatch workflow.

Read `skill.txt` first.

When the user says "Use codepatch workflow", read:
- `intent-router.txt`

For patch generation tasks, also read:
- `patch-generation-rules.txt`

For investigation/debugging tasks, also read:
- `investigation-rules.txt`

Default behavior:
- Do not directly edit files.
- Generate a unified git diff.
- Save patches under `.codepatch/ai-generated/` when file writing is available.
- Only run `codepatch apply <patch-file>` if the user explicitly asks to apply it.
- If apply is requested and no patch exists, generate from latest confirmed files first, then apply.
- Never call AI APIs.
- Never auto-apply fixes during investigation mode.
EOF
```

Restart Codex or open a new conversation after installing.

Important: the user should not need to write these details:

- return unified diff only
- no markdown
- use diff --git
- confirmed files
- save patch path
- apply command

Those are internal skill responsibilities.

## Intent Router

The user should not need to write long patch-format instructions. They can speak normally:

- "Investigate why QuickCall incoming call screen does not appear while app is backgrounded."
- "Fix it."
- "Generate the patch."
- "Apply it."
- "Verify it."

The skill maps those requests to the correct workflow.

### Investigation Intent

Triggered by phrases like:

- investigate
- analyze
- debug
- find why
- why does
- not working
- does not appear
- does not ring
- failing
- broken

Behavior:

- no patch
- no apply
- produce investigation report
- identify suspicious files
- identify missing context
- save confirmed files

Output files:

```text
.codepatch/ai-generated/<timestamp>-investigation.txt
.codepatch/ai-generated/<timestamp>-confirmed-files.txt
```

### Patch Generation Intent

Triggered by phrases like:

- fix it
- generate patch
- create patch
- create fix
- generate fix
- prepare fix
- prepare patch
- write patch
- generate diff
- patch this
- implement fix

Behavior:

- use latest confirmed files if available
- generate only a valid unified git diff
- save patch
- do not apply yet

Output file:

```text
.codepatch/ai-generated/<timestamp>-fix.patch
```

### Apply Intent

Triggered by phrases like:

- apply it
- apply the patch
- apply with codepatch
- run codepatch apply
- generate and apply
- fix and apply
- patch and apply

Behavior:

- apply latest generated patch with `codepatch apply <patch-file>`
- if no patch exists but confirmed files exist, generate a patch from those files, then apply it
- if neither patch nor confirmed files exist, ask for investigation or context
- never manually edit files as fallback

Apply is allowed only for explicit apply wording:

- apply it
- apply the patch
- apply with codepatch
- run codepatch apply
- generate and apply
- fix and apply
- patch and apply

Apply is not allowed for patch-only or investigation wording like "fix it", "generate fix", "create patch", "implement fix", "prepare patch", "investigate", or "analyze".

Bad old flow:

```text
User:
Apply with codepatch.

Assistant:
No patch exists.
```

New flow:

```text
User:
Apply with codepatch.

Assistant:
No patch existed, so I generated one from the latest confirmed files and applied it.
```

### Verify Intent

Triggered by phrases like:

- verify
- run checks
- run build
- run tests
- validate

Behavior:

```bash
codepatch verify --ai-report
```

If verification fails, point to the generated ai-report.

## Simple User Examples

Example 1:

```text
User:
Use codepatch workflow.
Investigate why QuickCall incoming call screen does not appear while app is backgrounded.
```

Expected skill behavior:

- investigation mode
- no patch
- report + confirmed files

Example 2:

```text
User:
Use codepatch workflow.
Fix it.
```

Expected skill behavior:

- patch mode
- uses latest confirmed files
- saves patch
- does not apply yet
- says `Patch generated. Apply with: codepatch apply <patch-file>`

Example 3:

```text
User:
Use codepatch workflow.
Fix and apply.
```

Expected skill behavior:

- patch generated
- patch applied with codepatch

Example 4:

```text
User:
Use codepatch workflow.
Apply it.
```

Expected skill behavior:

- applies latest patch with codepatch, or generates one from latest confirmed files and applies it

Example 5:

```text
User:
Use codepatch workflow.
Investigate why QuickCall incoming call screen does not appear while app is backgrounded.
Do not patch yet.
```

Expected skill behavior:

- writes `.codepatch/ai-generated/<timestamp>-investigation.txt`
- writes `.codepatch/ai-generated/<timestamp>-confirmed-files.txt`
- does not patch

```text
User:
Apply with codepatch.
```

Expected skill behavior:

- no patch existed, so it generates one from the latest confirmed files
- saves `.codepatch/ai-generated/<timestamp>-<description>.patch`
- runs `codepatch apply <patch-file>`
- reports changed files
- runs verification if requested or configured

## Patch-Only Workflow

Ask AI:

```text
Use codepatch workflow. Generate a patch only.
Fix the QuickCall ringtone bug using the provided context.
```

AI writes:

```text
.codepatch/ai-generated/20260523-quickcall-ringtone.patch
```

User runs:

```bash
codepatch apply .codepatch/ai-generated/20260523-quickcall-ringtone.patch
```

User reviews:

```bash
git diff
```

User verifies:

```bash
codepatch verify
```

## Patch + Apply Workflow

Only use this when the user explicitly asks to apply the patch.

User:

```text
Generate the patch and apply it with codepatch.
```

AI should:

1. Generate a valid unified git diff.
2. Save it under `.codepatch/ai-generated/`.
3. Run:

```bash
codepatch apply .codepatch/ai-generated/<timestamp-description>.patch
```

4. Report whether `codepatch` succeeded or failed.

If `codepatch apply` fails, show the error. Do not manually edit files as a fallback unless the user explicitly allows direct edits.

## Investigation Workflow

User:

```text
Investigate why QuickCall incoming call does not ring. Do not patch yet.
```

AI should:

1. Analyze likely flow.
2. Identify suspicious files.
3. List possible failure points.
4. Ask for missing context if needed.
5. Write an investigation report:

```text
.codepatch/ai-generated/YYYYMMDD-HHMMSS-investigation.txt
```

6. List confirmed files for the next patch-generation step.
7. Wait for user approval before generating a patch.

Example next step:

```bash
codepatch context --files \
  glyphMeetings/src/main/java/com/app/quickcall/QuickCallRingtoneManager.kt \
  glyphMeetings/src/main/java/com/app/quickcall/IncomingCallService.kt \
  > patch-prompt.txt
```

## Manual Application

If the AI cannot run shell commands, it should still output or save the patch and tell the user:

```bash
codepatch apply .codepatch/ai-generated/<patch-file>.patch
```

The helper script can also be used:

```bash
./codepatch-skill/scripts/apply-patch.sh .codepatch/ai-generated/<patch-file>.patch
```

## Safety Rules

- Never apply a patch without explicit user request.
- Never edit files directly unless the user explicitly disables the codepatch workflow.
- Never run destructive commands.
- Never run `git reset --hard`.
- Never delete files unless the patch explicitly contains a safe deletion and the user requested it.
- Never include secrets or credentials in patches.
- Never modify binary files.
- Never patch outside the repository root.
- If context is insufficient, ask for missing files or produce an investigation report.
- If confidence is low, do not generate a risky patch.

## How It Saves Tokens

The skill encourages compact, reviewable diffs instead of repeated full-file rewrites. It also separates investigation from patch generation, so the AI can first identify confirmed files and only later request focused context for the actual fix.
