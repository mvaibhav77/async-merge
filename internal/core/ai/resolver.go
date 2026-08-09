package ai

// Resolver resolves a merge prompt into replacement code for one conflict chunk.
type Resolver interface {
	Resolve(prompt string) (string, error)
}

// ResolveFunc adapts a function to the Resolver interface.
type ResolveFunc func(prompt string) (string, error)

func (f ResolveFunc) Resolve(prompt string) (string, error) {
	return f(prompt)
}

// DefaultResolver is the production Groq/Ollama resolver.
var DefaultResolver Resolver = ResolveFunc(ResolveWithLLM)
