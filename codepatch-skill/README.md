# codepatch-skill

`codepatch-skill` is a portable instruction package for AI coding assistants.

It makes the assistant patch-first and compact:

- generates investigation artifacts
- generates confirmed-files lists
- generates unified diff patch files
- applies through `codepatch apply` only when the user explicitly asks
- verifies through `codepatch verify` only when the user explicitly asks

The skill does not apply during patch generation.
The skill does not run raw builds/tests.
The skill does not edit source files.

The codepatch CLI is the only executor.

## Why This Exists

Patch-first behavior keeps the user in control:

- lower token usage
- safer review flow
- no agent apply loops
- no expensive build/test output in chat
- no hidden working tree changes

## Files

```text
codepatch-skill/
  README.md
  skill.txt
  intent-router.txt
  output-mode-rules.txt
  patch-generation-rules.txt
  investigation-rules.txt
  examples/
    simple-change-request.txt
    investigation-request.txt
    patch-request.txt
    apply-request.txt
    apply-and-verify-request.txt
    verify-request.txt
    generated.patch
```

## Default Config

```yaml
skill:
  mode: patch-first
  auto_apply: false
  auto_verify: false
  allow_shell_apply: false
  allow_shell_verify: false
  allow_source_edits: false
  output_mode: compact
```

Safe defaults:

- `auto_apply: false`
- `auto_verify: false`
- `allow_shell_apply: false`
- `allow_shell_verify: false`
- `allow_source_edits: false`

## Hard Rules

The AI must never:

- modify the working tree directly
- edit source files directly
- run `git apply`
- run `codepatch apply` without explicit apply intent
- run `codepatch verify` without explicit verify intent
- run Gradle/build/test/compile commands
- write outside `.codepatch/ai-generated/`

The AI may only:

- investigate
- inspect/read files if available
- generate investigation reports
- generate confirmed-files lists
- generate unified diff patch files
- run `codepatch apply` only for explicit apply intent
- run `codepatch verify` only for explicit verify intent

## Manual Flow

User:

```text
Use codepatch workflow.
Fix it.
```

AI:

```text
Patch generated:
.codepatch/ai-generated/fix.patch

Not applied.

Run:
codepatch apply .codepatch/ai-generated/fix.patch
```

Apply and verify still require explicit user requests.

## Intent Behavior

### Investigation

Allowed:

- inspect/read files
- write `.codepatch/ai-generated/<timestamp>-investigation.txt`
- write `.codepatch/ai-generated/<timestamp>-confirmed-files.txt`
- provide compact summary

Forbidden:

- generate patch unless user asks
- apply patch
- run codepatch
- run git apply
- run Gradle/build/test/verification
- edit source files

Compact output:

```text
Investigation saved:
.codepatch/ai-generated/20260523-investigation.txt

Likely cause:
- Background call handling is not started from the push path.

Confirmed files:
.codepatch/ai-generated/20260523-confirmed-files.txt

Next:
Generate patch.
```

### Patch Generation

Allowed:

- generate unified git diff
- save patch to `.codepatch/ai-generated/<timestamp>-<description>.patch`
- save patch metadata to `.codepatch/ai-generated/<timestamp>-<description>.patch.json`
- provide compact summary
- tell user the apply command

Forbidden:

- apply patch
- run `codepatch apply`
- run `git apply`
- run Gradle/build/test/verification
- edit source files

Compact output:

```text
Patch generated:
.codepatch/ai-generated/20260523-fix.patch

Not applied.

Run:
codepatch apply .codepatch/ai-generated/20260523-fix.patch
```

### Apply Intent

If the user says "apply it", "apply with codepatch", or "run codepatch apply", run apply only through `codepatch apply`.

If no patch exists but confirmed files exist:

- generate patch first
- save it under `.codepatch/ai-generated/`
- run apply only after the patch exists

Compact output:

```text
Applied:
.codepatch/ai-generated/20260523-fix.patch

Changed:
- PushService.kt
- NotificationRequestFragment.kt
```

### Verify Intent

If the user says "verify", "run tests", "run build", "run checks", "compile", or "run gradle", run verification only through `codepatch verify`.

Compact output:

```text
Verification:
passed
```

## Install In Codex

Codex native skills require a `SKILL.md` file. This package is portable, so `skill.txt` is the main instruction file. To install it as a Codex skill, create a small wrapper:

```bash
mkdir -p ~/.codex/skills/codepatch-skill
cp -R codepatch-skill/* ~/.codex/skills/codepatch-skill/
cat > ~/.codex/skills/codepatch-skill/SKILL.md <<'EOF'
---
name: codepatch-skill
description: Use when the user asks for source-code changes but wants compact codepatch artifacts, controlled apply, and controlled verification without direct source edits or raw build commands.
---

# codepatch-skill

Follow the compact codepatch workflow.

Read `skill.txt` first.

When the user says "Use codepatch workflow", read:
- `intent-router.txt`
- `output-mode-rules.txt`

For patch generation tasks, also read:
- `patch-generation-rules.txt`

For investigation/debugging tasks, also read:
- `investigation-rules.txt`

Default behavior:
- Use compact output mode.
- Write only `.codepatch/ai-generated/` artifacts.
- Do not edit source files.
- Do not run `git apply`.
- Do not run `codepatch apply` unless the user explicitly asks to apply.
- Do not run `codepatch verify` unless the user explicitly asks to verify.
- Do not run Gradle/build/test commands.
EOF
```

Restart Codex or open a new conversation after installing.
