package genkitvolcengine

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"sync"

	"github.com/firebase/genkit/go/ai"
	"github.com/firebase/genkit/go/core/api"
	"github.com/volcengine/volcengine-go-sdk/service/arkruntime"
)

// VolcEngine is the Genkit go plugin for VolcEngine.
type VolcEngine struct {
	client  *arkruntime.Client // VolcEngine API client.
	mu      sync.Mutex         // Mutex to control access.
	initted bool               // Whether the plugin has been initialized.
}

func VolcEngineWithAPIKey(apiKey string) *VolcEngine {
	return &VolcEngine{
		client: arkruntime.NewClientWithApiKey(apiKey),
	}
}

func VolcEngineWithClient(client *arkruntime.Client) *VolcEngine {
	return &VolcEngine{
		client: client,
	}
}

func (v *VolcEngine) Name() string {
	return PluginName
}

func (v *VolcEngine) Init(ctx context.Context) []api.Action {
	if v == nil {
		v = &VolcEngine{}
	}
	v.mu.Lock()
	defer v.mu.Unlock()

	if v.initted {
		panic("plugin already initialized")
	}

	var apiKey string
	if v.client == nil {
		apiKey := os.Getenv("VOLCENGINE_API_KEY")
		if apiKey == "" && v.client == nil {
			panic("VOLCENGINE_API_KEY environment variable is not set. Please set it or provide it in the plugin configuration.")
		}
	}
	if v.client == nil {
		v.client = arkruntime.NewClientWithApiKey(apiKey)
	}
	v.initted = true

	var actions []api.Action

	for name, opts := range supportedModel {
		actions = append(actions, v.DefineModel(name, opts).(api.Action))
	}

	return actions
}

func (v *VolcEngine) DefineModel(id string, opts *ai.ModelOptions) ai.Model {
	opts.Label = PluginName + "/" + opts.Label
	return ai.NewModel(PluginName+"/"+id, opts, func(ctx context.Context, input *ai.ModelRequest, cb func(context.Context, *ai.ModelResponseChunk) error) (*ai.ModelResponse, error) {
		// Create a new model generator with the VolcEngine client
		// log.Println("Using VolcEngine model:", id, "with options:", opts, "input", input)
		b, _ := json.Marshal(input)
		fmt.Println("Model request:", string(b))
		config, ok := input.Config.(map[string]any)
		if !ok {
			err := fmt.Errorf("invalid config format, must be a map[string]any")
			return nil, err
		}
		if _, exists := config["version"]; !exists {
			// If version is not specified, use the first version from the supported versions.
			config["version"] = opts.Versions[0]
		}
		generator := NewModelGenerator(v.client, config["version"].(string))

		// Add configuration if provided
		if input.Config != nil {
			generator = generator.WithConfig(input.Config)
		}

		// Add messages to the generator
		if len(input.Messages) > 0 {
			generator = generator.WithMessages(input.Messages)
		}

		// Add tools if provided
		if len(input.Tools) > 0 {
			generator = generator.WithTools(input.Tools)
		}

		// Generate the response
		return generator.Generate(ctx, cb)
	})
}

// Make sure VolcEngine implements the interfaces.
var (
	_ api.Plugin = &VolcEngine{}
)
