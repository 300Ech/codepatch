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
}

func RenderDefault() ([]byte, error) {
	return yaml.Marshal(Default())
}
