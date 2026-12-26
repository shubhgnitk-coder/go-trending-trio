// llmchat is a tiny terminal chat client for any OpenAI-compatible LLM API
// (OpenAI, Ollama, LocalAI). Inspired by trending Go LLM tooling.
package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/shubhgnitk-coder/go-trending-trio/llmchat/internal/chat"
)

func main() {
	base := flag.String("base", envOr("LLM_BASE_URL", "http://localhost:11434/v1"),
		"OpenAI-compatible base URL (Ollama default)")
	model := flag.String("model", envOr("LLM_MODEL", "llama3.2"), "model name")
	key := flag.String("key", os.Getenv("LLM_API_KEY"), "API key (optional for local)")
	system := flag.String("system", "You are a concise, helpful assistant.", "system prompt")
	oneShot := flag.String("p", "", "single prompt (non-interactive); omit for a REPL")
	flag.Parse()

	client := chat.New(*base, *key, *model)
	history := []chat.Message{{Role: "system", Content: *system}}

	ask := func(prompt string) int {
		history = append(history, chat.Message{Role: "user", Content: prompt})
		reply, err := client.Complete(context.Background(), history)
		if err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			return 1
		}
		history = append(history, chat.Message{Role: "assistant", Content: reply})
		fmt.Println(reply)
		return 0
	}

	if *oneShot != "" {
		os.Exit(ask(*oneShot))
	}

	fmt.Printf("llmchat — model=%s base=%s (type /exit to quit)\n", *model, *base)
	sc := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("\n> ")
		if !sc.Scan() {
			return
		}
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		if line == "/exit" || line == "/quit" {
			return
		}
		ask(line)
	}
}

func envOr(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
