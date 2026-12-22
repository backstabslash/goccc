// Renders the README demo: real goccc output over invented logs, inside a drawn terminal.
// Needs ffmpeg, a Go toolchain and the "Symbols Nerd Font Mono" font.
import { execFileSync, spawnSync } from "node:child_process";
import { appendFileSync, mkdirSync, mkdtempSync, readFileSync, rmSync, statSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { dirname, join, resolve } from "node:path";
import { fileURLToPath, pathToFileURL } from "node:url";
import { chromium } from "playwright";
import { assistant, HOME_SHOWN, projectDir, writeHistory } from "./logs.mjs";

const HERE = dirname(fileURLToPath(import.meta.url));
const OUT = resolve(process.env.DEMO_OUT ?? HERE);
const FPS = 20;
const SCENES = ["Watch it live", "Make it yours", "See the bill"];

const LOOKS = {
  dark: { bg: "#181c22", bar: "#1f262d", fg: "#e4e8ea", faint: "#7f8a93", rule: "#3a444d", dot: "#3a444d", accent: "#43c0d0", red: "#f0677f", yellow: "#e8b45a", green: "#7fc98f" },
  light: { bg: "#faf3e8", bar: "#f0e4d3", fg: "#3a2420", faint: "#8f7a6c", rule: "#d9c6b0", dot: "#d9c6b0", accent: "#a84f1f", red: "#b8282f", yellow: "#9a6200", green: "#5d7324" },
};

// The themes come from the guide, so the demo shows what a reader can paste.
const GUIDE = readFileSync(join(HERE, "../docs/statusline.md"), "utf8");
const guideTheme = (name) => JSON.parse(GUIDE.split(`### ${name}\n`)[1].match(/```json\n([^]*?)```/)[1]).statusline;
const PLAIN = { segments: ["session_cost", "today_cost", "ctx", "model", "pet"] };
const THEMES = { dark: ["Tide", "Bear"], light: ["Mint", "Honey"] };

const SESSION = "demo-session";
const CWD = `${HOME_SHOWN}/code/webshop`;
const c = (code, text) => `\x1b[${code}m${text}\x1b[0m`;
const tool = (name, arg) => `${c(32, "●")} ${c(1, name)}(${arg})`;
const said = (text) => `● ${text}`;
const sub = (text) => c(2, `  ⎿  ${text}`);

class Demo {
  constructor(page, work, theme) {
    Object.assign(this, { page, theme, home: join(work, "home"), work, shots: [], calls: 0, now: new Date() });
    this.transcript = join(projectDir(this.home, CWD), `${SESSION}.jsonl`);
    this.view = { title: "~/code/webshop", scenes: SCENES, scene: 0, rows: [] };
    this.log = [];
    this.typed = "";
    this.pet = "idle";
    this.spin = 0;
    this.context = 0;
    this.config = PLAIN;
    writeHistory(this.home, this.now);
  }

  goccc(args, input) {
    // Detached so -session-end finds no /dev/tty and prints to stderr instead.
    const run = spawnSync(join(this.work, "goccc"), args, {
      input: input && JSON.stringify(input),
      env: { ...process.env, NO_COLOR: "", HOME: this.home, XDG_CACHE_HOME: join(this.home, ".cache") },
      detached: true,
      encoding: "utf8",
    });
    if (run.error) throw run.error;
    return run.stdout || run.stderr;
  }

  spend(dollars, context) {
    this.context = context;
    const calls = 6;
    for (let i = 0; i < calls; i++) {
      const share = dollars / calls;
      const at = new Date(this.now.getTime() - 60_000 * Math.max(1, 38 - this.calls));
      appendFileSync(
        this.transcript,
        assistant({ id: `s${this.calls++}`, at, cwd: CWD, branch: "checkout-v2", input: 40, output: Math.round(share * 10_000), read: Math.round(share * 1_500_000), write: Math.round(share * 100_000) }),
      );
    }
  }

  statusline() {
    // goccc picks the pet's frame from the clock; pinning it keeps every recording identical.
    const frames = this.config.pet?.spinner ?? ["◐", "◓", "◑", "◒"];
    const pet = { ...this.config.pet, blink_every: 0, spinner: [frames[this.spin % frames.length]] };
    if (this.pet === "blink") pet.idle = pet.blink ?? "( -ᴗ-)";
    writeFileSync(join(this.home, ".goccc.json"), JSON.stringify({ statusline: { ...this.config, pet } }));
    const id = { session_id: SESSION };
    this.goccc(["-pet-state", this.pet === "blink" ? "idle" : this.pet], id);
    return this.goccc(["-statusline"], {
      ...id,
      model: { id: "claude-opus-5-6", display_name: "Opus 5.6" },
      context_window: { used_percentage: this.context, context_window_size: 1_000_000 },
      transcript_path: this.transcript,
      cwd: CWD.replace(HOME_SHOWN, this.home),
    });
  }

  async shoot(ms) {
    await this.page.evaluate((view) => draw(view), this.view);
    const file = join(this.work, `${String(this.shots.length).padStart(4, "0")}.png`);
    await this.page.screenshot({ path: file });
    this.shots.push({ file, ms });
  }

  async session(ms) {
    this.view.rows = [...this.log, "", "---", `${c(36, "❯")} ${this.typed}`, "---", this.statusline()];
    this.view.bottom = true;
    this.view.cursor = -3;
    await this.shoot(ms);
  }

  async prompt(text) {
    for (let i = 2; i < text.length + 2; i += 2) {
      this.typed = text.slice(0, i);
      await this.session(60);
    }
    await this.session(350);
    this.typed = "";
    this.log.push("", c(1, `❯ ${text}`), "");
    this.pet = "working";
  }

  async busy(ms) {
    for (let left = ms; left > 0; left -= 200) {
      this.spin++;
      await this.session(200);
    }
  }

  async finish(ms = 1100) {
    this.pet = "done";
    await this.session(ms);
    this.pet = "idle";
  }

  async command(text, args) {
    const before = [...this.view.rows, `${c(36, "~ ❯")} `];
    for (let i = 2; i < text.length + 2; i += 2) {
      this.view.rows = [...before.slice(0, -1), before.at(-1) + text.slice(0, i)];
      this.view.cursor = -1;
      await this.shoot(50);
    }
    await this.shoot(250);
    delete this.view.cursor;
    this.view.rows.push(...lines(this.goccc(args)));
  }

  async scrollTo(row, ms) {
    const from = this.view.scroll ?? 0;
    const steps = 8;
    for (let i = 1; i <= steps; i++) {
      const t = 1 - (1 - i / steps) ** 3;
      this.view.scroll = Math.round(from + (row * 32 - from) * t);
      await this.shoot(i === steps ? ms : 50);
    }
  }

  clear() {
    Object.assign(this.view, { rows: [], bottom: false, scroll: 0, title: "~" });
  }
}

// goccc resets styles at the start of the next line in places, so carry escapes along.
const lines = (out) => out.replace(/\n(\x1b\[0m)/g, "$1\n").replace(/\n$/, "").split("\n").map((row) => (/^(\x1b\[\dm)?─{80}/.test(row) ? "---" : row));

async function story(d) {
  d.log = [
    c(1, "❯ how are the builds?"),
    "",
    tool("Bash", "gh run list --limit 5"),
    sub("5 passed"),
    said("All green, but the checkout page takes 1.9s to load."),
    "",
    c(1, "❯ find out why"),
    "",
    tool("Read", "src/checkout/cart.ts"),
    sub("Read 212 lines"),
    said("Every cart item runs its own price query. I'll batch them."),
  ];
  d.spend(12.4, 34);
  await d.session(700);
  await d.prompt("do it, and add tests");
  await d.busy(600);
  d.log.push(tool("Edit", "src/checkout/cart.ts"), sub("Added 31 lines, removed 12 lines"));
  d.spend(2.7, 46);
  await d.busy(1000);
  d.log.push(tool("Write", "src/checkout/cart.test.ts"), sub("Wrote 64 lines"));
  d.spend(2.9, 55);
  await d.busy(1000);
  d.log.push(tool("Bash", "npm test"), sub("42 passed"));
  d.spend(1.2, 58);
  await d.busy(800);
  d.log.push("", said("Done. Checkout went from 1.9s to 240ms."));
  await d.finish(1500);

  d.view.scene = 1;
  await d.prompt("now make my statusline pretty");
  await d.busy(600);
  const [first, second] = THEMES[d.theme].map(guideTheme);
  const { cap, pet, ...icons } = first.segment_options;
  const builtin = { ...first, segment_options: icons, powerline: { alert_style: "text" } };
  const palette = first.powerline.palette.slice(0, 3).join('", "');
  for (const [config, added, context] of [
    [builtin, '"style": "powerline"', 61],
    [first, `"palette": ["${palette}", …]`, 61],
    [second, `"pet": { "idle": "${second.pet.idle}" }`, 71],
  ]) {
    d.config = config;
    d.log.push(tool("Edit", "~/.goccc.json"), c(32, `  +  ${added}`));
    d.spend(0.4, context);
    await d.busy(1600);
  }
  d.log.push("", said("Meet your new statusline."));
  await d.finish(1500);
  await d.session(700);
  d.pet = "blink";
  await d.session(200);
  d.pet = "idle";
  await d.session(500);

  d.view.scene = 2;
  d.clear();
  await d.command("goccc -days 7 -all -top 2", ["-days", "7", "-all", "-top", "2"]);
  await d.shoot(2000);
  const at = (text) => d.view.rows.findIndex((row) => row.includes(text)) - 1;
  await d.scrollTo(at("DAILY BREAKDOWN"), 1600);
  await d.scrollTo(at("PROJECT BREAKDOWN"), 1600);
  d.clear();
  await d.command("goccc -tools -days 7 -top 4", ["-tools", "-days", "7", "-top", "4"]);
  await d.scrollTo(at("TOOL BREAKDOWN"), 2600);
}

function encode(shots, work, file) {
  const list = shots.map(({ file, ms }) => `file '${file}'\nduration ${ms / 1000}`);
  writeFileSync(join(work, "shots.txt"), `${list.join("\n")}\nfile '${shots.at(-1).file}'\n`);
  const palette = `fps=${FPS},split[a][b];[a]palettegen=max_colors=256:stats_mode=diff[p];[b][p]paletteuse=dither=none:diff_mode=rectangle`;
  execFileSync("ffmpeg", ["-y", "-loglevel", "error", "-f", "concat", "-safe", "0", "-i", join(work, "shots.txt"), "-vf", palette, file]);
}

const browser = await chromium.launch();
mkdirSync(OUT, { recursive: true });
for (const theme of ["light", "dark"]) {
  const work = mkdtempSync(join(tmpdir(), "goccc-demo-"));
  try {
    execFileSync("go", ["build", "-o", join(work, "goccc"), "."], { cwd: resolve(HERE, "..") });
    const page = await browser.newPage({ viewport: { width: 1200, height: 750 } });
    await page.goto(pathToFileURL(join(HERE, "page.html")).href);
    await page.evaluate(async (vars) => {
      for (const [name, value] of Object.entries(vars)) document.body.style.setProperty(`--${name}`, value);
      await Promise.all([...document.fonts].map((font) => font.load()));
    }, LOOKS[theme]);
    const demo = new Demo(page, work, theme);
    await story(demo);
    const file = join(OUT, `demo-${theme}.gif`);
    encode(demo.shots, work, file);
    const seconds = demo.shots.reduce((sum, { ms }) => sum + ms, 0) / 1000;
    console.log(`${file}: ${seconds.toFixed(1)}s, ${(statSync(file).size / 1e6).toFixed(2)} MB`);
  } finally {
    rmSync(work, { recursive: true, force: true });
  }
}
await browser.close();
