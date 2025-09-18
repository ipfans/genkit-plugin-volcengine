# GenKit VolcEngine Plugin Example

This is an example project demonstrating how to use the `genkit-plugin-volcengine` plugin, which provides Firebase GenKit integration with VolcEngine's models.

## Project Structure

```
example/
├── main.go        # Main application entry point
├── go.mod         # Go module definition
├── Taskfile.yml   # Task automation configuration
└── README.md      # Project documentation
```

## Quick Start

### Prerequisites

- Go 1.24.1 or higher
- Node.js (for installing GenKit CLI)
- VolcEngine API Key

### 1. Setup Environment

Set up the development environment:

```bash
# Using Task command (recommended)
task setup

# Or manually
go mod tidy
npm install -g genkit-cli@latest
```

### 2. Configure API Key

Set your VolcEngine API Key as an environment variable:

```bash
export VOLCENGINE_API_KEY="your_volcengine_api_key_here"
```

Or create a `.env` file:

```bash
echo "VOLCENGINE_API_KEY=your_volcengine_api_key_here" > .env
```

### 3. Run the Example

Start the development server:

```bash
# Using Task command (recommended)
task

# Or manually
genkit start -- go run .
```

The server will start at `http://localhost:8080` and the GenKit development UI will open in your browser.

## Code Overview

### main.go

```go
package main

import (
	"context"
	"net/http"
	"os"

	"github.com/firebase/genkit/go/genkit"
	"github.com/firebase/genkit/go/plugins/server"
	volcengine "github.com/ipfans/genkit-plugin-volcengine"
)

func main() {
	ctx := context.Background()

	// Initialize GenKit with VolcEngine plugin
	genkit.Init(
		ctx,
		genkit.WithPlugins(
			volcengine.VolcEngineWithAPIKey(
				os.Getenv("VOLCENGINE_API_KEY"),
			),
		),
	)

	// Start the server
	mux := http.NewServeMux()
	_ = server.Start(ctx, ":8080", mux)
}
```

This simple example:

1. Reads the VolcEngine API Key from environment variables
2. Initializes GenKit with the VolcEngine plugin
3. Starts an HTTP server listening on port 8080

### Features

- ✅ Text generation
- ✅ Streaming responses
- ✅ Tool calling
- ✅ Multimodal support (images, audio, video)

## Usage Examples

After starting the server, you can use the GenKit development UI to:

1. Select a VolcEngine model (e.g., `doubao-1.6`)
2. Enter prompt text
3. Test model responses
4. Experience streaming generation

## Task Commands

The project uses [Task](https://taskfile.dev) to manage common commands:

```bash
# Run development server
task

# Setup development environment
task setup
```

## Environment Variables

| Variable             | Description        | Required |
| -------------------- | ------------------ | -------- |
| `VOLCENGINE_API_KEY` | VolcEngine API key | Yes      |

## Notes

- Ensure your VolcEngine account has sufficient quota
- API Key must have permission to access Doubao models
- Use `.env` file for environment variables in development

## Related Links

- [Firebase GenKit Documentation](https://firebase.dev)
- [VolcEngine Developer Platform](https://console.volcengine.com/)
