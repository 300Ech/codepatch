package report

import (
	"strings"
	"testing"
)

func TestFilterLogKeepsAndroidFailuresAndDropsNoise(t *testing.T) {
	raw := strings.Join([]string{
		"Downloading https://services.gradle.org/distributions/gradle.zip",
		"> Task :app:compileDebugKotlin FAILED",
		"e: /repo/app/src/main/java/Foo.kt:(12, 8): Unresolved reference 'bar'.",
		"Starting a Gradle Daemon",
		"w: /repo/app/src/main/java/Foo.kt:(3, 1): warning",
		"Execution failed for task ':app:compileDebugKotlin'.",
	}, "\n")

	result := FilterLog(raw, 120)
	got := strings.Join(result.Lines, "\n")

	if strings.Contains(got, "Downloading") || strings.Contains(got, "Gradle Daemon") {
		t.Fatalf("expected noise to be dropped:\n%s", got)
	}
	if !strings.Contains(got, "compileDebugKotlin FAILED") {
		t.Fatalf("expected failed task line:\n%s", got)
	}
	if !strings.Contains(got, "Foo.kt") {
		t.Fatalf("expected Kotlin compiler error:\n%s", got)
	}
	if len(result.Locations) == 0 {
		t.Fatal("expected at least one file location")
	}
}
