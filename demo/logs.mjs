import { mkdirSync, writeFileSync } from "node:fs";
import { join } from "node:path";

export const HOME_SHOWN = "/home/dev";

const OPUS = "claude-opus-5-6";
const SONNET = "claude-sonnet-5-6";
const HAIKU = "claude-haiku-5-5";
const FABLE = "claude-fable-5-2";

const PROJECTS = [
  { name: "webshop", weight: 1, branches: ["main", "checkout-v2"] },
  { name: "api-gateway", weight: 0.62, branches: ["main", "rate-limits"] },
  { name: "ml-notebooks", weight: 0.33, branches: ["main"] },
  { name: "dotfiles", weight: 0.08, branches: ["main"] },
];
// Newest first: how busy each of the last seven days was.
const DAYS = [0.35, 1, 0.7, 1.25, 0.45, 0.2, 0.85];
const MODELS = [
  [OPUS, 0.62],
  [SONNET, 0.86],
  [HAIKU, 0.96],
  [FABLE, 1],
];
const TOOLS = [
  ["Bash", 0.36, 0.05],
  ["Read", 0.62, 0.02],
  ["Edit", 0.82, 0.03],
  ["mcp__github__get_pull_request", 0.88, 0.01],
  ["Write", 0.94, 0.01],
  ["Agent", 0.975, 0],
  ["Skill", 1, 0],
];
const AGENTS = [
  ["Explore", 0.6, 150],
  ["general-purpose", 0.88, 260],
  ["code-reviewer", 1, 190],
];
const SKILLS = [
  ["frontend-design", 0.5],
  ["debugging", 0.8],
  ["release-notes", 1],
];
const AVAILABLE = [...SKILLS.map(([name]) => name), "pdf", "dataviz"];

function random(seed) {
  return () => {
    seed = (seed + 0x6d2b79f5) | 0;
    let t = Math.imul(seed ^ (seed >>> 15), 1 | seed);
    t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t;
    return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
  };
}

const line = (entry) => `${JSON.stringify(entry)}\n`;

export const projectDir = (home, cwd) => join(home, ".claude", "projects", cwd.replace(/[/.]/g, "-"));

export function assistant({ id, at, model = OPUS, branch = "main", cwd, input, output, read, write, content = [] }) {
  return line({
    type: "assistant",
    requestId: `req_${id}`,
    timestamp: at.toISOString(),
    gitBranch: branch,
    cwd,
    message: {
      model,
      content,
      usage: {
        input_tokens: input,
        output_tokens: output,
        cache_read_input_tokens: read,
        cache_creation_input_tokens: write,
        cache_creation: { ephemeral_5m_input_tokens: write, ephemeral_1h_input_tokens: 0 },
      },
    },
  });
}

export function writeHistory(home, now = new Date()) {
  const rand = random(7);
  const pick = (table) => {
    const roll = rand();
    return table.find((row) => roll < row[1]);
  };
  let id = 0;
  const midnight = new Date(now.getFullYear(), now.getMonth(), now.getDate());

  for (const project of PROJECTS) {
    const cwd = `${HOME_SHOWN}/code/${project.name}`;
    const dir = projectDir(home, cwd);
    mkdirSync(dir, { recursive: true });

    DAYS.forEach((busy, ago) => {
      const start = new Date(midnight);
      start.setDate(start.getDate() - ago);
      const span = ago === 0 ? now - midnight : 22 * 3600_000;
      const calls = Math.round(170 * busy * project.weight);
      let log = "";
      for (let i = 0; i < calls; i++) {
        const at = new Date(start.getTime() + (span * (i + 0.5)) / calls);
        const [model] = pick(MODELS);
        const [tool, , failing] = pick(TOOLS);
        const use = { type: "tool_use", id: `toolu_${++id}`, name: tool, input: {} };
        let seconds = 2;
        if (tool === "Agent") {
          const [agent, , average] = pick(AGENTS);
          use.input.subagent_type = agent;
          seconds = average * (0.6 + rand() * 0.8);
        }
        if (tool === "Skill") use.input.skill = pick(SKILLS)[0];
        log += assistant({
          id,
          at,
          model,
          cwd,
          branch: project.branches[Math.floor(rand() * project.branches.length)],
          input: Math.round(2 + rand() * 40),
          output: Math.round(300 + rand() * 1500),
          read: Math.round(40_000 + rand() * (model === HAIKU ? 40_000 : 160_000)),
          write: Math.round(1500 + rand() * 9000),
          content: [use],
        });
        log += line({
          type: "user",
          timestamp: new Date(at.getTime() + seconds * 1000).toISOString(),
          message: { content: [{ type: "tool_result", tool_use_id: use.id, is_error: rand() < failing }] },
        });
      }
      log += line({
        type: "attachment",
        timestamp: start.toISOString(),
        attachment: { type: "skill_listing", content: AVAILABLE.map((name) => `- ${name}: demo`).join("\n") },
      });
      writeFileSync(join(dir, `${project.name}-${ago}.jsonl`), log);
    });
  }
}
