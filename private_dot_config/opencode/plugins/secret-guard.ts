import { spawnSync } from "node:child_process"
import { homedir } from "node:os"
import { join } from "node:path"

// Blocks shell commands that are known to leak credentials into the transcript.
// The pattern list lives in the shared checker so all agent harnesses use the
// same one. The guard fails open when the checker is missing or cannot run.
const checker = join(homedir(), ".agents", "hooks", "check-secret-leak.sh")

type ToolInput = { tool: string }
type ToolOutput = { args?: { command?: unknown } }

export default {
  id: "secret-guard",

  async server() {
    return {
      "tool.execute.before": async (input: ToolInput, output: ToolOutput) => {
        if (input.tool !== "bash") return
        const command = output.args?.command
        if (typeof command !== "string" || command === "") return

        const result = spawnSync(checker, [command], { encoding: "utf8" })
        if (result.error || result.status !== 1) return

        throw new Error(
          `Blocked: ${result.stdout.trim()}. This command can leak credentials into the session transcript.`,
        )
      },
    }
  },
}
