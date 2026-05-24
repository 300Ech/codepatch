# codepatch

## 1. What is codepatch?

`codepatch` is a CLI and AI skill workflow for producing, applying, and verifying AI-generated unified git diff patches safely.

The core split is simple:

- AI investigates and generates patch artifacts.
- `codepatch` applies patches and runs verification.
- Human approves when apply and verify happen.

## 2. Why codepatch exists

`codepatch` exists mainly to reduce AI token usage while keeping source changes safe and reviewable.

Without `codepatch`, AI agents often waste tokens by:

- narrating every shell step
- dumping large Gradle/test logs into chat
- editing source files directly
- running builds/tests directly
- applying patches with raw git commands

`codepatch` moves execution into one controlled CLI path.

## 3. Token Savings Philosophy

Large Gradle, lint, and test output can consume thousands of tokens if sent directly to AI.

`codepatch` reduces token usage by:

- using compact AI responses
- generating compact investigation reports
- generating compact unified diffs
- avoiding direct build/test logs in chat
- delegating patch application to the CLI
- delegating verification/build/test execution to the CLI
- generating compact AI reports for failures
- keeping execution and safety checks centralized

The intended workflow is patch-first, compact, and human-controlled.

## 4. Single Source of Truth

This README defines the intended workflow.

### AI skill

The AI skill:

- investigates
- analyzes
- generates unified git diff patches
- generates investigation reports
- generates confirmed-files lists
- writes artifacts under `.codepatch/ai-generated/`
- may execute only these commands, and only when the user explicitly asks:
  - `codepatch apply <patch>`
  - `codepatch verify`
  - `codepatch verify --ai-report`
- uses compact mode by default

The AI skill must never execute:

- `git apply`
- `git patch`
- `gradlew`
- direct tests/builds/lint
- direct source edits

### codepatch CLI

The CLI:

- validates patches
- applies patches safely
- runs configured verification commands
- summarizes verification output
- generates compact AI reports
- handles safety checks
- collects metrics

### Human

The human:

- controls the workflow
- approves fixes
- decides when to apply
- decides when to verify

## 5. Recommended workflow

Main usage is skill-driven.

User:

```text
Use codepatch workflow.

QuickCall incoming call screen does not appear while app is backgrounded.
Investigate and generate a fix patch.
```

Expected AI behavior:

- investigate
- summarize the likely cause compactly
- generate a unified diff patch
- save the patch under `.codepatch/ai-generated/`
- do not apply automatically
- do not verify automatically

Expected compact AI output:

```text
Patch generated:
.codepatch/ai-generated/20260523-quickcall-background-call.patch

Likely cause:
Incoming call UI path is not triggered from the background push/notification flow.

Not applied.
```

Then:

User:

```text
Apply it.
```

Expected AI behavior:

```bash
codepatch apply .codepatch/ai-generated/20260523-quickcall-background-call.patch
```

Then optionally:

User:

```text
Verify it.
```

Expected AI behavior:

```bash
codepatch verify
```

## 6. Investigation workflow

Investigation is for understanding the issue before writing a patch.

Default investigation behavior:

- no patch
- no apply
- no verify
- compact summary only

Generated artifacts:

- `.codepatch/ai-generated/<timestamp>-investigation.txt`
- `.codepatch/ai-generated/<timestamp>-confirmed-files.txt`

The confirmed-files artifact lists the files that are most relevant for a later patch.

## 7. Patch generation workflow

Patch generation creates a reviewable unified git diff.

The AI:

- reads the relevant files
- keeps the change minimal
- generates a valid unified git diff
- saves it under `.codepatch/ai-generated/<timestamp>-<description>.patch`
- saves metadata next to it as `<patch>.json`
- explains the root cause and fix briefly

The AI does not edit source files directly. Source changes happen only after `codepatch apply` runs.

## 8. Apply workflow

The AI may trigger apply only when the user explicitly requests apply.

Allowed:

```bash
codepatch apply .codepatch/ai-generated/<timestamp>-fix.patch
```

Forbidden:

```bash
git apply .codepatch/ai-generated/<timestamp>-fix.patch
git patch .codepatch/ai-generated/<timestamp>-fix.patch
```

Bad:

```text
AI directly runs git apply.
AI edits source files.
```

Good:

```text
AI delegates application to codepatch apply.
```

`codepatch apply` keeps patch validation, safety checks, and output format controlled.

## 9. Verify workflow

Verification commands are configured in `.codepatch.yml`.

Only `codepatch verify` executes verification commands such as:

- Gradle
- tests
- detekt
- lint

The AI must never run those commands directly.

Allowed:

```bash
codepatch verify
codepatch verify --ai-report
```

Forbidden:

```bash
./gradlew test
./gradlew assembleDebug
./gradlew lint
```

`codepatch verify --ai-report` writes a compact failure report for AI analysis instead of dumping raw logs into chat.

## 10. AI skill responsibilities

The AI skill is responsible for:

- investigation
- analysis
- compact root cause summaries
- unified git diff generation
- investigation reports
- confirmed-files artifacts
- patch artifacts under `.codepatch/ai-generated/`

The AI skill is not responsible for:

- manual git patch application
- direct source edits
- direct Gradle/test/lint execution
- raw verification log analysis
- deciding to apply or verify without user approval

## 11. CLI responsibilities

The `codepatch` CLI is responsible for execution.

It:

- validates patches before applying
- applies patches safely
- runs verification commands from `.codepatch.yml`
- captures raw command output
- summarizes verification output
- creates compact AI reports
- records metrics
- enforces safety checks

## 12. Safety model

Safety is centralized in the CLI.

`codepatch apply`:

- validates patch format
- checks patch size
- runs patch safety checks before changing files
- protects unrelated working tree changes
- keeps apply output compact
- records apply metrics

`codepatch verify`:

- runs only configured commands
- captures full logs outside chat
- prints compact summaries
- can generate AI-ready reports

The AI does not bypass these checks with raw shell commands.

## 13. Compact Output

The codepatch workflow uses compact mode by default.
The AI should not narrate investigation or execution.
Detailed reports are saved as artifacts.

Chat output should only include:

- artifact path
- likely cause
- next command/action

Default max chat output:

- investigation: max 5 bullets
- patch generated: max 5 lines
- apply result: max 5 lines
- verify result: max 8 lines

Forbidden in compact output:

- tool usage narration
- file exploration narration
- command execution narration
- reasoning step narration
- branch inspection narration
- internal router decisions

Verbose mode is only for explicit user requests.

Investigation output:

```text
Investigation saved:
.codepatch/ai-generated/20260523-investigation.txt

Likely cause:
- Background call handling is not connected to the push path.

Confirmed files:
.codepatch/ai-generated/20260523-confirmed-files.txt

Next:
Generate patch.
```

Patch output:

```text
Patch generated:
.codepatch/ai-generated/20260523-fix.patch

Not applied.

Run:
codepatch apply .codepatch/ai-generated/20260523-fix.patch
```

Apply output:

```text
Applied:
.codepatch/ai-generated/20260523-fix.patch

Changed:
- PushService.kt
```

Verify output:

```text
Verification:
passed
```

## 14. Metrics

Metrics are collected by the CLI, not the AI.

Metrics include:

- estimated token usage
- context size
- verification compression
- patch size
- changed files
- raw log size
- AI report size

Metrics stay compact by default and are stored under `.codepatch/metrics/`.

## 15. Configuration

Configuration lives in `.codepatch.yml`.

Example:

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

apply:
  allow_codepatch_dirty: true

skill:
  mode: patch-first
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

Important defaults:

- `auto_apply: false`
- `auto_verify: false`
- `allow_shell_apply: false`
- `allow_shell_verify: false`
- `allow_source_edits: false`

These defaults mean the AI does not apply or verify unless the user explicitly asks, and never through raw shell execution.

## 16. Legacy/manual workflow

Advanced users can still use a manual patch flow.

Example:

1. Ask an AI to generate a unified git diff.
2. Save it as `changes.patch`.
3. Run `codepatch apply`.
4. Run `codepatch verify` if needed.

User runs:
codepatch apply changes.patch

User runs if desired:
codepatch verify

This is not the main workflow. Prefer:

```text
Use codepatch workflow.
```

## 17. Commands reference

### `codepatch init`

Creates a default `.codepatch.yml` and updates `.gitignore`.

### `codepatch investigate`

Generates compact investigation artifacts under `.codepatch/`.

### `codepatch context`

Generates compact context for AI. Can read confirmed files from an investigation.

### `codepatch compress-prompt`

Compresses verbose task wording into shorter AI-ready instructions.

### `codepatch repo-map`

Writes a lightweight repo map to `.codepatch/repo-map.txt`.

### `codepatch apply <patch>`

Validates and applies a patch safely.

Useful option:

```bash
codepatch apply --from-clipboard
codepatch apply fix.patch --repo /path/to/repo
```

### `codepatch verify`

Runs verification commands from `.codepatch.yml`.

Useful option:

```bash
codepatch verify --ai-report
```

### `codepatch report`

Regenerates an AI report from the latest verification session.

### `codepatch metrics`

Shows compact local metrics.

### `codepatch clean`

Deletes local runtime artifacts under `.codepatch/` while keeping `.codepatch.yml`.
