package agent

import "os"

// EnvFlag is the process environment variable that enables the agent path.
const EnvFlag = "ASYNC_MERGE_AGENT"

// Enabled reports whether ASYNC_MERGE_AGENT=1 (agent loop instead of one-shot).
func Enabled() bool {
	return os.Getenv(EnvFlag) == "1"
}
