import { spawnSync } from "node:child_process"
import { homedir } from "node:os"
import { join } from "node:path"

// Blocks shell commands that are known to leak credentials into the transcript.
// The pattern list lives in the shared checker so all agent harnesses use the
// same one. The guard fails open when the checker is missing or cannot run.
const checker = join(homedir(), ".agents", "hooks", "check-secret-leak.sh")

type ToolEvent = { tool: string; input: unknown }

type PluginContext = {
  tool: {
    hook(name: "execute.before", handler: (event: ToolEvent) => void): Promise<unknown>
  }
}

export default {
  id: "secret-guard",

  async setup(ctx: PluginContext) {
    await ctx.tool.hook("execute.before", event => {
      if (event.tool !== "shell") return
      const command = (event.input as { command?: unknown } | undefined)?.command
      if (typeof command !== "string" || command === "") return

      const result = spawnSync(checker, [command], { encoding: "utf8" })
      if (result.error || result.status !== 1) return

      throw new Error(
        `Blocked: ${result.stdout.trim()}. This command can leak credentials into the session transcript.`,
      )
    })
  },
}
