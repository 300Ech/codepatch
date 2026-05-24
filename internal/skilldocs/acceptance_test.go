package skilldocs_test

import (
	"strings"
	"testing"
)

func TestAcceptanceCaseA_FixIt(t *testing.T) {
	doc := strings.ToLower(readIntentRouter(t))
	// User: "Use codepatch workflow. Fix it."
	// Expected: patch generated, apply command printed, not applied.
	mustContain(t, doc, "- fix it")
	mustContain(t, doc, "generate patch artifact only")
	mustContain(t, doc, "patch generated:")
	mustContain(t, doc, "not applied")
}

func TestAcceptanceCaseB_FixAndApply(t *testing.T) {
	doc := strings.ToLower(readIntentRouter(t))
	// User: "Use codepatch workflow. Fix and apply." Expected: compact apply result.
	mustContain(t, doc, "- fix and apply")
	mustContain(t, doc, "apply response:")
	mustContain(t, doc, "applied:")
	mustContain(t, doc, "changed:")
}

func TestAcceptanceCaseC_VerifyIt(t *testing.T) {
	doc := strings.ToLower(readIntentRouter(t))
	// User: "Use codepatch workflow. Verify it." Expected: compact verification result.
	mustContain(t, doc, "- verify it")
	mustContain(t, doc, "verify response:")
	mustContain(t, doc, "verification:")
	mustContain(t, doc, "failed")
}

func TestAcceptanceCaseD_Investigate(t *testing.T) {
	doc := strings.ToLower(readIntentRouter(t))
	// User: "Use codepatch workflow. Investigate why..."
	// Expected: investigation report, confirmed files, no patch, no apply, no verify.
	mustContain(t, doc, "- investigate")
	mustContain(t, doc, "write only .codepatch/ai-generated/ investigation artifacts")
	mustContain(t, doc, "do not patch")
	mustContain(t, doc, "do not apply")
	mustContain(t, doc, "do not verify")
}

func TestIntentDecision_ApplyIt(t *testing.T) {
	doc := strings.ToLower(readIntentRouter(t))
	mustContain(t, doc, "- apply it")
	mustContain(t, doc, "if no patch exists and confirmed files exist:")
	mustContain(t, doc, "generate patch artifact only")
	mustContain(t, doc, "apply response:")
	mustContain(t, doc, "applied:")
}
