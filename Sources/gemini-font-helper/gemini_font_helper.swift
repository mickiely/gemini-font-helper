import Foundation
import GoogleGenerativeAI

@main
struct App {
    static func main() async {
        guard let apiKey = ProcessInfo.processInfo.environment["GEMINI_API_KEY"] else {
            print("Error: GEMINI_API_KEY is missing.")
            return
        }

        let model = GenerativeModel(name: "gemini-2.5-flash", apiKey: apiKey)

        print("------------------------------------------------")
        print("🤖 Gemini Connected (gemini-2.5-flash)")
        print("   Type your request below. (Type 'quit' to exit)")
        print("------------------------------------------------")

        while true {
            print("\nYou: ", terminator: "")
            guard let userInput = readLine() else { break }
            
            if userInput.trimmingCharacters(in: .whitespacesAndNewlines).lowercased() == "quit" {
                print("See ya!")
                break
            }

            do {
                print("...", terminator: "") // Loading indicator
                let response = try await model.generateContent(userInput)
                if let text = response.text {
                    print("\rGemini: \(text)")
                }
            } catch {
                print("\n❌ Error: \(error)")
            }
        }
    }
}
