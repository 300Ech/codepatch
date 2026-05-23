# codepatch-skill

`codepatch-skill` is a portable instruction package for AI coding assistants.

It makes the assistant a patch producer only:

- generates investigation artifacts
- generates confirmed-files lists
- generates unified diff patch files
- tells the human which command to run manually

The skill does not apply patches.
The skill does not run builds/tests.
The skill does not edit source files.

The codepatch CLI is the executor. The human runs the executor.

## Why This Exists

Patch-producer-only behavior keeps the user in control:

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
  mode: patch-producer-only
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

- modify the working tree
- edit source files directly
- apply patches
- run `git apply`
- run `codepatch apply`
- run `codepatch verify`
- run Gradle/build/test/compile commands
- write outside `.codepatch/ai-generated/`

The AI may only:

- investigate
- inspect/read files if available
- generate investigation reports
- generate confirmed-files lists
- generate unified diff patch files
- tell the user which command to run manually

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

Changed:
- PushService.kt

Not applied.

Run:
codepatch apply .codepatch/ai-generated/fix.patch
```

User manually runs:

```bash
codepatch apply .codepatch/ai-generated/fix.patch
```

Then:

```bash
codepatch verify
```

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

Confirmed files:
.codepatch/ai-generated/20260523-confirmed-files.txt

Next:
Generate patch.
```

### Patch Generation

Allowed:

- generate unified git diff
- save patch to `.codepatch/ai-generated/<timestamp>-<description>.patch`
- provide compact summary
- tell user the manual apply command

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

Changed:
- PushService.kt
- NotificationRequestFragment.kt

Not applied.

Run:
codepatch apply .codepatch/ai-generated/20260523-fix.patch
```

### Apply Intent

If the user says "apply it", "apply with codepatch", or "run codepatch apply", the AI does not apply.

If no patch exists but confirmed files exist:

- generate patch first
- save it under `.codepatch/ai-generated/`
- tell the user the manual command

Compact output:

```text
Patch ready:
.codepatch/ai-generated/20260523-fix.patch

Run manually:
codepatch apply .codepatch/ai-generated/20260523-fix.patch
```

### Verify Intent

If the user says "verify", "run tests", "run build", "run checks", "compile", or "run gradle", the AI does not verify.

Compact output:

```text
Run manually:
codepatch verify --ai-report
```

## Install In Codex

Codex native skills require a `SKILL.md` file. This package is portable, so `skill.txt` is the main instruction file. To install it as a Codex skill, create a small wrapper:

```bash
mkdir -p ~/.codex/skills/codepatch-skill
cp -R codepatch-skill/* ~/.codex/skills/codepatch-skill/
cat > ~/.codex/skills/codepatch-skill/SKILL.md <<'EOF'
---
name: codepatch-skill
description: Use when the user asks for source-code changes but wants the AI to generate reviewable unified git diffs without editing source files, applying patches, or running verification.
---

# codepatch-skill

Follow the patch-producer-only codepatch workflow.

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
- Do not apply patches.
- Do not run `git apply`.
- Do not run `codepatch apply`.
- Do not run `codepatch verify`.
- Do not run Gradle/build/test commands.
EOF
```

Restart Codex or open a new conversation after installing.
