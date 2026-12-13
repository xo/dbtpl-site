// llms.txt: the index of the site for agents, with a link to the Markdown
// twin of each page. See https://llmstxt.org and src/lib/twins.ts.
import type { APIRoute } from "astro";
import { groups, pages, twinPath } from "../lib/twins";

export const GET: APIRoute = async ({ site }) => {
  const base = site ?? new URL("https://dbtpl.xoxo.sh");
  const all = await pages();
  const lines = [
    "# dbtpl",
    "",
    "> dbtpl is a command line code generator. It reads the schema of a database, or the result of a SQL query, through github.com/xo/dbmeta, and writes Go code, JSON, YAML, a Graphviz or Mermaid diagram or a CREATE script from Go templates. It reaches 47 drivers. Install: go install github.com/xo/dbtpl@latest.",
    "",
    "Each link below is the Markdown of a page. Every example on the site is a folder with a schema, the commands and the files that dbtpl writes, and a test runs it against SQLite. /llms-full.txt holds every page in one file, and /api/databases.json lists every database that dbtpl links as JSON.",
  ];
  for (const [label, dir] of groups) {
    const inGroup = all.filter((p) => p.id.startsWith(dir + "/"));
    if (inGroup.length === 0) continue;
    lines.push("", `## ${label}`, "");
    for (const p of inGroup) {
      const desc = p.data.description ? `: ${p.data.description}` : "";
      lines.push(`- [${p.data.title}](${new URL(twinPath(p), base)})${desc}`);
    }
  }
  lines.push(
    "",
    "## Optional",
    "",
    `- [Databases, as JSON](${new URL("/api/databases.json", base)}): every database that dbtpl links, its URL scheme, dialect, tier, insert and upsert modes, and Go driver`,
    "- [Source code](https://github.com/xo/dbtpl): the generator, its templates, its decisions and its tests",
    "- [dbmeta](https://dbmeta.xoxo.sh): the library that reads the schema for dbtpl"
  );
  return new Response(lines.join("\n") + "\n", {
    headers: { "Content-Type": "text/plain; charset=utf-8" },
  });
};
