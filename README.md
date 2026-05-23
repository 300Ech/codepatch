# codepatch

`codepatch` is a macOS CLI for safely applying AI-generated unified git diffs to a source repository.

It does not call an AI provider. You can use ChatGPT, Gemini, Claude, Copilot, or any other tool to generate the diff. `codepatch` only helps you generate context, validate the returned patch, apply it safely, show the final diff, and run optional verification commands.

## Install

```bash
go install github.com/300Ech/codepatch/cmd/codepatch@latest
```

If `codepatch` is not found after installing, add Go's bin directory to your zsh `PATH`:

```bash
echo 'export PATH="$(go env GOPATH)/bin:$PATH"' >> ~/.zshrc
source ~/.zshrc
```

Then verify the install:

```bash
codepatch --help
```

For local development:

```bash
go build ./cmd/codepatch
```

## Workflow

Run `codepatch` from the root of the repository you want to patch, not from the `codepatch` source directory.

Initialize each project once:

```bash
codepatch init
```

That creates `.codepatch.yml` in the current repository and adds `.codepatch/` to `.gitignore` for runtime artifacts. Commit or edit `.codepatch.yml` like any other project config.

For each AI patch workflow:

```bash
codepatch context --files app/src/main/java/Foo.kt > prompt.txt
# paste prompt.txt into any AI
# save the AI response as changes.patch
codepatch apply changes.patch
codepatch verify
```

Example:

```bash
cd ~/Projects/my-android-app
codepatch init
codepatch context --files app/src/main/java/Foo.kt > prompt.txt
```

Review `git diff` before committing. The AI generates the diff; `codepatch` validates and applies it.

## Commands

### `codepatch init`

Creates a default `.codepatch.yml` in the repository root and creates or updates `.gitignore` with:

```text
.codepatch/
!.codepatch.yml
```

Use `--no-gitignore` to leave `.gitignore` unchanged.

### `codepatch context`

Generates a copy-friendly context block for an AI.

```bash
codepatch context --files app/src/main/java/Foo.kt app/src/main/java/Bar.kt
codepatch context --files app/src/main/java/Foo.kt --minimal
codepatch context --symbol FooViewModel
codepatch context --around-error .codepatch/sessions/20260523-143000/verify.summary.txt
codepatch context --changed
codepatch context --deps app/src/main/java/Foo.kt
codepatch context --files app/src/main/java/Foo.kt --budget 6000
codepatch context --from-investigation .codepatch/investigations/20260523-150000/confirmed-files.txt
```

Plain `context` includes only files explicitly passed with `--files`. Smart modes can derive smaller context from changed files, symbols, error summaries, or local dependencies. Ignored files and files larger than `max_file_size_kb` are skipped.

Phase 3 adds smart context compression. It uses lightweight Kotlin/Java/XML heuristics, not a full AST engine. Reliability wins over token savings: when confidence is low, include more context.

Useful flags:

- `--minimal`: strip imports and collapse unrelated code.
- `--symbol FooViewModel`: include a matching symbol summary and snippet.
- `--around-error file`: parse file/line errors and include nearby code windows.
- `--changed`: include files changed in the current git diff.
- `--deps Foo.kt`: include the file plus nearby local dependencies.
- `--budget 6000`: cap output with approximate token counting.
- `--strip-imports`: omit package/import lines with an `// imports omitted` marker.
- `--compression light|medium|aggressive`: compact prompt instructions.

### `codepatch compress-prompt`

Compresses verbose task wording into compact, AI-ready instructions without calling an AI API.

```bash
codepatch compress-prompt prompt.txt --compression medium
cat prompt.txt | codepatch compress-prompt --compression aggressive
```

### `codepatch repo-map`

Writes a lightweight symbol map to `.codepatch/repo-map.txt`.

```bash
codepatch repo-map
```

## Metrics

Metrics are automatic for normal `codepatch` usage. Relevant commands record local metrics and print a short summary at the end:

- `codepatch context`
- `codepatch investigate`
- `codepatch fix-context`
- `codepatch verify --ai-report`
- `codepatch apply`
- `codepatch report`
- `codepatch compress-prompt`
- `codepatch repo-map`

Metrics are local-only and stored under:

```text
.codepatch/metrics/
  latest.json
  history.jsonl
  sessions/<timestamp>.json
```

Each metrics run also writes workflow metadata under `.codepatch/sessions/<session_id>/metadata.json` so later commands can correlate local workflow steps.

Example:

```bash
codepatch context --files Foo.kt Bar.kt
```

Output includes:

```text
Metrics:
- files: 2 included, 0 skipped
- estimated tokens: 3,420
- saved: .codepatch/metrics/latest.json
```

Token counts are estimates. `codepatch` uses:

```text
estimated_tokens = ceil(character_count / 4)
```

Real provider billing may differ. The estimate is meant for comparing runs over time, not exact billing.

Hide the terminal summary while still recording metrics:

```bash
codepatch context --files Foo.kt --no-metrics-summary
```

### Metrics Commands

Show latest metrics:

```bash
codepatch metrics summary
```

Show history:

```bash
codepatch metrics history
```

Compare codepatch against another tool:

```bash
codepatch metrics compare \
  --baseline-name cursor \
  --baseline-input 48000 \
  --baseline-output 17000 \
  --codepatch-input 12000 \
  --codepatch-output 3500 \
  --task quickcall-background-call
```

Reset local metrics:

```bash
codepatch metrics reset --yes
```

### How To Measure Token Savings

1. Run the same task with Cursor or another agent.
2. Record provider token usage if available.
3. Run the task with `codepatch`.
4. Compare:

```bash
codepatch metrics compare \
  --baseline-name cursor \
  --baseline-input <tokens> \
  --baseline-output <tokens> \
  --codepatch-input <tokens> \
  --codepatch-output <tokens> \
  --task <task-name>
```

### `codepatch investigate`

Builds diagnostic context when you know the symptom but not the files.

```bash
codepatch investigate "incoming call does not ring"

codepatch investigate \
  --module glyphMeetings \
  --feature quickcall \
  --budget 9000 \
  --write-confirmed-template \
  "incoming call does not ring"
```

Investigation mode is for analysis, not patching. It never calls an AI API, never applies patches, and does not ask the AI to return a diff. It writes a session under:

```text
.codepatch/investigations/<timestamp>/
  investigation-prompt.txt
  candidate-files.txt
  ranked-files.txt
  flow-map.txt
  snippets.txt
  confirmed-files.txt
```

It also writes latest AI-facing artifacts under the repository root:

```text
.codepatch/ai-generated/<timestamp>-investigation.txt
.codepatch/ai-generated/<timestamp>-confirmed-files.txt
```

Paste `investigation-prompt.txt` into any AI and ask it to identify likely flow, suspicious files, missing context, and `Confirmed files`. Edit `confirmed-files.txt` if needed, then generate normal patch context:

```bash
codepatch context --from-investigation .codepatch/investigations/<timestamp>/confirmed-files.txt > patch-prompt.txt
```

Then paste `patch-prompt.txt` into an AI when you are ready to request a unified diff.

## Portable AI Skill

This repository also includes `codepatch-skill/`, a provider-agnostic instruction package for AI coding assistants.

Use it when you want an AI assistant to follow the codepatch workflow:

- never edit source files
- generate a unified git diff first
- save the diff under `.codepatch/ai-generated/`
- never run `codepatch apply`
- never run `codepatch verify`
- never run Gradle/build/test commands
- tell the user which command to run manually
- use investigation mode for low-confidence bug reports

The skill can be used with ChatGPT, Gemini, Claude, Codex, Cursor, Copilot Chat, or any assistant that supports custom instructions, project rules, or skills.

Start with:

```text
codepatch-skill/skill.txt
```

For stricter patch rules, also provide:

```text
codepatch-skill/patch-generation-rules.txt
```

For diagnostic workflows, also provide:

```text
codepatch-skill/investigation-rules.txt
```

### Installing The Skill In Codex

Codex native skills require a `SKILL.md` file. The portable package uses `skill.txt`, so install it with a small wrapper:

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

Restart Codex or open a new conversation, then verify:

```bash
ls ~/.codex/skills/codepatch-skill
```

### `codepatch apply`

Validates and applies a patch.

```bash
codepatch apply changes.patch
codepatch apply --from-clipboard
```

By default, `apply` refuses to run if source files have uncommitted changes. If the only dirty files are under `.codepatch/`, it continues and prints:

```text
Working tree has only codepatch artifacts; continuing.
```

Use `--allow-dirty` to override source-file dirty checks.

Safety behavior:

- verifies the current directory is inside a git repository
- saves the incoming patch under `.codepatch/ai-generated/` when it is not already there
- rejects markdown fences, prose outside the diff, absolute paths, `../`, binary patches, and patches over the configured size
- runs `git apply --check` before modifying files
- creates a safety branch named `codepatch/apply-YYYYMMDD-HHMMSS` unless `--no-branch` is used
- applies with `git apply --3way`
- prints changed files and diff stats

`apply` does not run project verification. `git apply --check` is only patch validation. Run `codepatch verify` separately when you want project checks.

Use `--show-diff` to print the full diff after applying.

### `codepatch clean`

Deletes local runtime artifacts under `.codepatch/` while keeping `.codepatch.yml`.

```bash
codepatch clean
codepatch clean --yes
```

It removes:

```text
.codepatch/ai-generated/
.codepatch/patches/
.codepatch/metrics/
.codepatch/sessions/
.codepatch/investigations/
```

### `codepatch verify`

Runs verification commands from `.codepatch.yml`.

```bash
codepatch verify
codepatch verify --ai-report
codepatch verify --ai-report --always-report
```

Use `--ai-report` after applying a patch when verification fails. It writes a compact fix prompt under `.codepatch/sessions/<timestamp>/ai-report.txt`, plus the raw log, summarized errors, changed files, original patch when available, and current applied diff. No AI API is called.

If verification succeeds, `--ai-report` does not generate a report unless `--always-report` is also passed.

Session layout:

```text
.codepatch/
  sessions/
    <timestamp>/
      original.patch
      applied.diff
      files-changed.txt
      verify.raw.log
      verify.summary.txt
      ai-report.txt
```

The Phase 2 loop stays manual:

```text
local verify
local log cleanup
local AI report
manual AI fix patch
local apply
```

`codepatch` never auto-applies fixes, never calls an AI provider, and never resets the repo.

### `codepatch report`

Regenerates `ai-report.txt` from the latest `.codepatch/sessions/<timestamp>/` directory.

```bash
codepatch report
```

### `codepatch fix-context`

Generates a smaller copy-friendly context block for fixing a failed patch. It uses the latest session's current diff, verification summary, and only affected files.

```bash
codepatch fix-context > fix-prompt.txt
```

## Configuration

Example `.codepatch.yml`:

```yaml
verify:
  - ./gradlew detekt
  - ./gradlew test
  - ./gradlew assembleDebug

ignore:
  - build/
  - .gradle/
  - .idea/
  - node_modules/
  - .git/

max_file_size_kb: 200
max_files: 30
max_patch_size_kb: 512
context_budget_tokens: 6000
max_lines_around_error: 60

ai_report:
  max_log_lines: 120
  max_diff_lines: 400
  include_full_diff: true
  include_changed_files: true
  include_raw_log_path: true

compression:
  mode: medium

minimal_context:
  strip_imports: true
  collapse_unchanged_code: true
  include_repo_map: true

repo_map:
  enabled: true
  max_symbols_per_file: 20

investigation:
  max_candidate_files: 30
  max_files_in_prompt: 12
  max_snippets_per_file: 3
  snippet_context_lines: 40
  include_tests: true
  include_recent_git_files: true
  include_repo_map: true
  keyword_groups:
    android_call:
      - ringtone
      - AudioManager
      - audio focus
      - NotificationChannel
      - foreground service
      - fullScreenIntent
      - FirebaseMessagingService
      - push
      - wake lock
      - telecom

apply:
  allow_codepatch_dirty: true

skill:
  mode: patch-producer-only
  auto_apply: false
  auto_verify: false
  allow_shell_apply: false
  allow_shell_verify: false
  allow_source_edits: false

metrics:
  enabled: true
  print_summary: true
  token_chars_ratio: 4
  history_enabled: true
```

The AI report filters common Android/Kotlin failure output, including Kotlin and Java compiler errors, Android resource linking errors, Gradle task failures, detekt findings, and unit test failures. It avoids full Gradle noise, repeated stack traces, download logs, daemon logs, unrelated warnings, and successful task output.

## AI Patch Prompt

Use this with any AI after generating context with `codepatch context`:

```text
You are a source-code patch generator.

Your job is to modify the provided files by returning ONLY a valid unified git diff.

Rules:
- Return ONLY the diff.
- No markdown.
- No explanations.
- No code fences.
- Use `diff --git a/path b/path` format.
- Only modify files included in the provided context.
- Do not invent paths.
- Do not modify files outside the provided context unless explicitly requested.
- Preserve the existing code style.
- Include enough context in each hunk.
- Prefer small, surgical changes.
- If the request cannot be completed safely with the provided context, return an empty diff.

User request:
<WRITE THE REQUEST HERE>

Files:
<PASTE CODEPATCH CONTEXT HERE>
```
