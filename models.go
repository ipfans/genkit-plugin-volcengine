package genkitvolcengine

import (
	"github.com/firebase/genkit/go/ai"
)

const (
	// PluginName is the name of this plugin.
	PluginName = "volcengine"
)

var (
	BasicText = &ai.ModelSupports{
		Multiturn:   true,  // 是否支持多轮对话？
		Tools:       true,  // 是否支持工具调用？
		ToolChoice:  true,  // 是否支持工具选择？
		SystemRole:  true,  // 是否支持系统角色？
		Media:       false, // 是否支持多模态输入（如图像、音频等）？
		Constrained: ai.ConstrainedSupportAll,
	}

	Multimodal = &ai.ModelSupports{
		Multiturn:   true, // 是否支持多轮对话？
		Tools:       true, // 是否支持工具调用？
		ToolChoice:  true, // 是否支持工具选择？
		SystemRole:  true, // 是否支持系统角色？
		Media:       true, // 是否支持多模态输入（如图像、音频等）？
		Constrained: ai.ConstrainedSupportNoTools,
	}

	supportedModel = map[string]*ai.ModelOptions{
		"doubao-seed-1-6": {
			Label:    "Doubao Seed 1.6 ",
			Stage:    ai.ModelStageStable,
			Supports: Multimodal,
			Versions: []string{"doubao-seed-1-6-250615"},
		},
		"doubao-seed-1-6-vision": {
			Label:    "Doubao Seed 1.6 Vision",
			Stage:    ai.ModelStageStable,
			Supports: Multimodal,
			Versions: []string{"doubao-seed-1-6-vision-250815"},
		},
		"doubao-seed-1-6-flash": {
			Label:    "Doubao Seed 1.6 Flash",
			Stage:    ai.ModelStageStable,
			Supports: Multimodal,
			Versions: []string{
				"doubao-seed-1-6-flash-250828",
				"doubao-seed-1-6-flash-250715",
				"doubao-seed-1-6-flash-250615",
			},
		},
		"deepseek-r1": {
			Label:    "DeepSeek R1",
			Stage:    ai.ModelStageStable,
			Supports: BasicText,
			Versions: []string{"deepseek-r1-250120"},
		},
		"deepseek-v3": {
			Label:    "DeepSeek V3",
			Stage:    ai.ModelStageStable,
			Supports: BasicText,
			Versions: []string{"deepseek-v3-250324"},
		},
		"deepseek-v3-1": {
			Label:    "DeepSeek V3.1",
			Stage:    ai.ModelStageStable,
			Supports: BasicText,
			Versions: []string{"deepseek-v3-1-250821"},
		},
	}
)
