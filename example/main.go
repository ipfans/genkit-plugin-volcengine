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
	genkit.Init(
		ctx,
		genkit.WithPlugins(
			volcengine.VolcEngineWithAPIKey(
				os.Getenv("VOLCENGINE_API_KEY"),
			),
		),
	)

	mux := http.NewServeMux()
	_ = server.Start(ctx, ":8080", mux)
}
