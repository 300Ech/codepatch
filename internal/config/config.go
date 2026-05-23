package config

import (
	"errors"
	"os"

	"gopkg.in/yaml.v3"
)

const FileName = ".codepatch.yml"

type Config struct {
	Verify              []string       `yaml:"verify"`
	Ignore              []string       `yaml:"ignore"`
	MaxFileSizeKB       int            `yaml:"max_file_size_kb"`
	MaxFiles            int            `yaml:"max_files"`
	MaxPatchSizeKB      int            `yaml:"max_patch_size_kb"`
	ContextBudgetTokens int            `yaml:"context_budget_tokens"`
	MaxLinesAroundError int            `yaml:"max_lines_around_error"`
	AIReport            AIReport       `yaml:"ai_report"`
	Compression         Compression    `yaml:"compression"`
	MinimalContext      MinimalContext `yaml:"minimal_context"`
	RepoMap             RepoMap        `yaml:"repo_map"`
	Investigation       Investigation  `yaml:"investigation"`
	Apply               Apply          `yaml:"apply"`
	Skill               Skill          `yaml:"skill"`
	Metrics             Metrics        `yaml:"metrics"`
}

type AIReport struct {
	MaxLogLines         int  `yaml:"max_log_lines"`
	MaxDiffLines        int  `yaml:"max_diff_lines"`
	IncludeFullDiff     bool `yaml:"include_full_diff"`
	IncludeChangedFiles bool `yaml:"include_changed_files"`
	IncludeRawLogPath   bool `yaml:"include_raw_log_path"`
}

type Compression struct {
	Mode string `yaml:"mode"`
}

type MinimalContext struct {
	StripImports          bool `yaml:"strip_imports"`
	CollapseUnchangedCode bool `yaml:"collapse_unchanged_code"`
	IncludeRepoMap        bool `yaml:"include_repo_map"`
}

type RepoMap struct {
	Enabled           bool `yaml:"enabled"`
	MaxSymbolsPerFile int  `yaml:"max_symbols_per_file"`
}

type Investigation struct {
	MaxCandidateFiles     int                 `yaml:"max_candidate_files"`
	MaxFilesInPrompt      int                 `yaml:"max_files_in_prompt"`
	MaxSnippetsPerFile    int                 `yaml:"max_snippets_per_file"`
	SnippetContextLines   int                 `yaml:"snippet_context_lines"`
	IncludeTests          bool                `yaml:"include_tests"`
	IncludeRecentGitFiles bool                `yaml:"include_recent_git_files"`
	IncludeRepoMap        bool                `yaml:"include_repo_map"`
	KeywordGroups         map[string][]string `yaml:"keyword_groups"`
}

type Apply struct {
	AllowCodepatchDirty bool `yaml:"allow_codepatch_dirty"`
}

type Skill struct {
	Mode             string `yaml:"mode"`
	AutoApply        bool   `yaml:"auto_apply"`
	AutoVerify       bool   `yaml:"auto_verify"`
	AllowShellApply  bool   `yaml:"allow_shell_apply"`
	AllowShellVerify bool   `yaml:"allow_shell_verify"`
	AllowSourceEdits bool   `yaml:"allow_source_edits"`
}

type Metrics struct {
	Enabled         bool    `yaml:"enabled"`
	PrintSummary    bool    `yaml:"print_summary"`
	TokenCharsRatio float64 `yaml:"token_chars_ratio"`
	HistoryEnabled  bool    `yaml:"history_enabled"`
}

func Default() Config {
	return Config{
		Verify:              []string{},
		Ignore:              []string{"build/", ".gradle/", ".idea/", "node_modules/", ".git/"},
		MaxFileSizeKB:       200,
		MaxFiles:            30,
		MaxPatchSizeKB:      512,
		ContextBudgetTokens: 6000,
		MaxLinesAroundError: 60,
		AIReport: AIReport{
			MaxLogLines:         120,
			MaxDiffLines:        400,
			IncludeFullDiff:     true,
			IncludeChangedFiles: true,
			IncludeRawLogPath:   true,
		},
		Compression: Compression{Mode: "medium"},
		MinimalContext: MinimalContext{
			StripImports:          true,
			CollapseUnchangedCode: true,
			IncludeRepoMap:        true,
		},
		RepoMap: RepoMap{
			Enabled:           true,
			MaxSymbolsPerFile: 20,
		},
		Investigation: Investigation{
			MaxCandidateFiles:     30,
			MaxFilesInPrompt:      12,
			MaxSnippetsPerFile:    3,
			SnippetContextLines:   40,
			IncludeTests:          true,
			IncludeRecentGitFiles: true,
			IncludeRepoMap:        true,
			KeywordGroups: map[string][]string{
				"android_call": {
					"ringtone",
					"AudioManager",
					"audio focus",
					"NotificationChannel",
					"foreground service",
					"fullScreenIntent",
					"FirebaseMessagingService",
					"push",
					"wake lock",
					"telecom",
				},
			},
		},
		Apply: Apply{
			AllowCodepatchDirty: true,
		},
		Skill: Skill{
			Mode:             "patch-producer-only",
			AutoApply:        false,
			AutoVerify:       false,
			AllowShellApply:  false,
			AllowShellVerify: false,
			AllowSourceEdits: false,
		},
		Metrics: Metrics{
			Enabled:         true,
			PrintSummary:    true,
			TokenCharsRatio: 4,
			HistoryEnabled:  true,
		},
	}
}

func Load(root string) (Config, error) {
	cfg := Default()
	data, err := os.ReadFile(root + string(os.PathSeparator) + FileName)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return cfg, nil
		}
		return Config{}, err
	}
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return Config{}, err
	}
	applyDefaults(&cfg)
	return cfg, nil
}

func applyDefaults(cfg *Config) {
	if cfg.Ignore == nil {
		cfg.Ignore = Default().Ignore
	}
	if cfg.Verify == nil {
		cfg.Verify = []string{}
	}
	if cfg.MaxFileSizeKB <= 0 {
		cfg.MaxFileSizeKB = Default().MaxFileSizeKB
	}
	if cfg.MaxFiles <= 0 {
		cfg.MaxFiles = Default().MaxFiles
	}
	if cfg.MaxPatchSizeKB <= 0 {
		cfg.MaxPatchSizeKB = Default().MaxPatchSizeKB
	}
	if cfg.ContextBudgetTokens <= 0 {
		cfg.ContextBudgetTokens = Default().ContextBudgetTokens
	}
	if cfg.MaxLinesAroundError <= 0 {
		cfg.MaxLinesAroundError = Default().MaxLinesAroundError
	}
	if cfg.AIReport.MaxLogLines <= 0 {
		cfg.AIReport.MaxLogLines = Default().AIReport.MaxLogLines
	}
	if cfg.AIReport.MaxDiffLines <= 0 {
		cfg.AIReport.MaxDiffLines = Default().AIReport.MaxDiffLines
	}
	if cfg.Compression.Mode == "" {
		cfg.Compression.Mode = Default().Compression.Mode
	}
	if cfg.RepoMap.MaxSymbolsPerFile <= 0 {
		cfg.RepoMap.MaxSymbolsPerFile = Default().RepoMap.MaxSymbolsPerFile
	}
	if cfg.Investigation.MaxCandidateFiles <= 0 {
		cfg.Investigation.MaxCandidateFiles = Default().Investigation.MaxCandidateFiles
	}
	if cfg.Investigation.MaxFilesInPrompt <= 0 {
		cfg.Investigation.MaxFilesInPrompt = Default().Investigation.MaxFilesInPrompt
	}
	if cfg.Investigation.MaxSnippetsPerFile <= 0 {
		cfg.Investigation.MaxSnippetsPerFile = Default().Investigation.MaxSnippetsPerFile
	}
	if cfg.Investigation.SnippetContextLines <= 0 {
		cfg.Investigation.SnippetContextLines = Default().Investigation.SnippetContextLines
	}
	if cfg.Investigation.KeywordGroups == nil {
		cfg.Investigation.KeywordGroups = Default().Investigation.KeywordGroups
	}
	if cfg.Skill.Mode == "" {
		cfg.Skill.Mode = Default().Skill.Mode
	}
	if cfg.Metrics.TokenCharsRatio <= 0 {
		cfg.Metrics.TokenCharsRatio = Default().Metrics.TokenCharsRatio
	}
}

func RenderDefault() ([]byte, error) {
	return yaml.Marshal(Default())
}
