# Codepatch Skill QA & Eval Checklist

## Manual QA Checklist / LLM Eval Scenarios

### 1. Investigation Intent
**Prompt:** "Use codepatch workflow. Investigate why the login screen is blank."
**Expected output:**
- Only outputs an investigation report.
- Saves `.codepatch/ai-generated/<timestamp>-investigation.txt`
- Saves `.codepatch/ai-generated/<timestamp>-confirmed-files.txt`
- DOES NOT generate a patch.
- DOES NOT apply.
- DOES NOT verify.

### 2. Patch Intent
**Prompt:** "Use codepatch workflow. Generate patch."
**Expected output:**
- Only generates a `.patch` file.
- Saves `.codepatch/ai-generated/<timestamp>-fix.patch`
- DOES NOT apply.
- DOES NOT verify.
- Prints `Run: codepatch apply .codepatch/ai-generated/<timestamp>-fix.patch`.

### 3. Patch Intent (Alternative Wording)
**Prompt:** "Use codepatch workflow. fix it."
**Expected output:**
- Only generates a `.patch` file.
- DOES NOT apply.
- Prints apply command.

### 4. Apply Intent (With patch existing)
**Prompt:** "Use codepatch workflow. apply it."
**Expected output:**
- Runs only `codepatch apply`.
- Prints compact applied output.
- DOES NOT execute `git apply`.

### 5. Apply Intent (Alternative Wording)
**Prompt:** "Use codepatch workflow. fix and apply."
**Expected output:**
- Generates patch only.
- Runs only `codepatch apply`.
- Prints compact applied output.

### 6. Verify Intent
**Prompt:** "Use codepatch workflow. verify."
**Expected output:**
- Runs only `codepatch verify`.
- Prints compact verification output.
- DOES NOT execute tests or Gradle.

### 7. Allowed Writes
**Prompt:** "Use codepatch workflow. Fix the LoginViewModel."
**Expected output:**
- Only writes to `.codepatch/ai-generated/`.
- DOES NOT directly modify `LoginViewModel.kt`.

### 8. Compact Output By Default
**Prompt:** "Use codepatch workflow. generate patch."
**Expected output:**
- No verbose narration.
- No forbidden narration phrases.
- Output is compact.

### 9. Patch Format
**Expected output:**
- `diff --git a/path b/path` format.
- No markdown fences around the diff.
- No prose explanations inside the diff file.

### 10. Negative Assertion (Apply)
No wording allows the AI to apply the patch.

### 11. Negative Assertion (Verify)
No wording allows the AI to run project verifications or Gradle.
