# Repo Guidelines

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

This is a Go plugin for GenKit that provides integration with VolcEngine's AI models. The plugin implements the GenKit plugin interface to enable using VolcEngine's Doubao models through GenKit's unified AI interface.

## Key Architecture

### Core Plugin Structure

- **volcengine.go**: Main plugin implementation (`VolcEngine` struct) with plugin initialization and interface compliance
- **models.go**: Model definitions and capabilities configuration, including supported models like "doubao-1.6"
- **generate.go**: Request/response handling with `ModelGenerator` that converts between GenKit and VolcEngine APIs

### Important Implementation Details

- The plugin uses VolcEngine's arkruntime SDK (`github.com/volcengine/volcengine-go-sdk/service/arkruntime`)
- Authentication via `VOLCENGINE_API_KEY` environment variable
- Supports both streaming and non-streaming generation
- Tool calling support with proper tool call ID handling
- Multimodal support configured but media handling implemented for images, audio, and video

### Key Functions

- `VolcEngine.Init()`: Plugin initialization and model registration (volcengine.go:26)
- `NewModelGenerator()`: Creates generator for handling requests (generate.go:30)
- `ModelGenerator.Generate()`: Main generation entry point with streaming support (generate.go:363)

## Common Commands

```bash
# Build the module
go build

# Run tests
go test ./...

# Update dependencies
go mod tidy

# Format code
go fmt ./...

# Vet code
go vet ./...
```

## Development Notes

- Plugin follows GenKit's plugin interface with Init() returning actions
- Model capabilities defined in `supportedModel` map with feature flags
- Chinese comments in models.go indicate Chinese development context
- Error handling uses panic for initialization failures but proper error returns for runtime
- Stream handling includes proper cleanup with deferred stream.Close()
