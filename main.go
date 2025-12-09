package main

import (
	"bufio"
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/generative-ai-go/genai"
	"google.golang.org/api/iterator"
	"google.golang.org/api/option"
)

func main() {
	// 1. Get API Key
	apiKey := os.Getenv("GEMINI_API_KEY")
	if apiKey == "" {
		log.Fatal("Error: GEMINI_API_KEY environment variable not set. Run: export GEMINI_API_KEY=\"your_key\"")
	}

	ctx := context.Background()
	client, err := genai.NewClient(ctx, option.WithAPIKey(apiKey))
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	// 2. Locate Log File (or create dummy if missing for testing)
	homeDir, err := os.UserHomeDir()
	if err != nil {
		log.Fatal(err)
	}
	logPath := filepath.Join(homeDir, "Desktop", "FONT GOBBLER", "font_gobbler.log")

	logContent := ""
	if _, err := os.Stat(logPath); err == nil {
		contentBytes, err := os.ReadFile(logPath)
		if err == nil {
			logContent = string(contentBytes)
			fmt.Printf("✅ Found real logs at: %s\n", logPath)
		}
	} else {
		// Create a dummy log for testing purposes
		fmt.Printf("⚠️  No real log found at %s. Using dummy data for testing.\n", logPath)
		logContent = `
[2025-10-23 14:00:01] Font Gobbler started.
[2025-10-23 14:00:05] Destination set to: /Users/mick/Fonts/MyCollection
[2025-10-23 14:01:20] Font Gobbler complete (moved): HelveticaNeue.ttf
[2025-10-23 14:01:22] Duplicate found: Arial.ttf
[2025-10-23 14:02:15] Renamed and moved: Futura.ttf → Futura_1.ttf
[2025-10-23 14:05:00] Error gobbling: CorruptedFont.otf — The file is damaged.
`
	}

	initialPrompt := fmt.Sprintf(`
You are the AI Assistant for "Font Gobbler".
Key terminology:
- "Chew Confirmed"/"Moved": Success.
- "Duplicate": Skipped.
- "Conflict Pivot"/"Renamed": Renamed.

Logs:
---
%s
---
`, logContent)

	// 3. Auto-Discovery Loop
	// We will try every available model until one works.
	fmt.Println("🔍 Scanning for a working Gemini model...")
	var cs *genai.ChatSession
	var workingModelName string

	iter := client.ListModels(ctx)
	for {
		m, err := iter.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			log.Fatal(err)
		}

		// Only try models that claim to support content generation
		supportsGen := false
		for _, method := range m.SupportedGenerationMethods {
			if strings.Contains(strings.ToLower(method), "generatecontent") {
				supportsGen = true
				break
			}
		}

		if supportsGen {
			fmt.Printf("   ...testing %s ", m.Name)
			model := client.GenerativeModel(m.Name)
			session := model.StartChat()
			
			// Test the connection by sending the initial context
			_, err := session.SendMessage(ctx, genai.Text(initialPrompt))
			if err == nil {
				fmt.Println("✅ SUCCESS!")
				cs = session
				workingModelName = m.Name
				break // We found a winner!
			} else {
				fmt.Printf("❌ (Failed: %v)\n", err)
			}
		}
	}

	if cs == nil {
		fmt.Println("\n❌ FATAL: Could not find any working model for your API key.")
		fmt.Println("   This usually means your API Key is restricted or the models are offline.")
		os.Exit(1)
	}

	// 4. Start Chat
	fmt.Println("------------------------------------------------")
	fmt.Printf("🤖 Connected using: %s\n", workingModelName)
	fmt.Println("   Ask about your logs! (Type 'quit' to exit)")
	fmt.Println("------------------------------------------------")

	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("\nYou: ")
		if !scanner.Scan() {
			break
		}
		userInput := scanner.Text()
		if strings.ToLower(userInput) == "quit" || strings.ToLower(userInput) == "exit" {
			break
		}

		fmt.Print("Gobbler AI: ... \r")
		resp, err := cs.SendMessage(ctx, genai.Text(userInput))
		if err != nil {
			fmt.Printf("Error: %v\n", err)
			continue
		}

		for _, cand := range resp.Candidates {
			if cand.Content != nil {
				for _, part := range cand.Content.Parts {
					fmt.Printf("Gobbler AI: %s\n", part)
				}
			}
		}
	}
}
