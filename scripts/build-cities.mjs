// Builds web/public/data/cities.json from GeoNames (https://www.geonames.org, CC BY 4.0).
//
//   Download cities15000.zip and admin1CodesASCII.txt from
//   https://download.geonames.org/export/dump/ into an empty folder, unzip, then:
//   node scripts/build-cities.mjs /path/to/that/folder
//
// The subset: every populated place in cities15000 (except historical, abandoned
// and destroyed ones), keeping only what the birth form needs. Rows are sorted by
// population, so search results can rank by position and no population is shipped.
import fs from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";

const src = process.argv[2];
if (!src) {
  console.error("usage: node scripts/build-cities.mjs <folder with cities15000.txt and admin1CodesASCII.txt>");
  process.exit(1);
}
const read = (f) => fs.readFileSync(path.join(src, f), "utf8").split("\n").filter(Boolean).map((l) => l.split("\t"));
const adminName = new Map(read("admin1CodesASCII.txt").map((c) => [c[0], c[1]]));

/** A list of distinct strings, and a function giving each one's index. */
function table() {
  const list = [], index = new Map();
  return { list, at: (s) => index.get(s) ?? (index.set(s, list.push(s) - 1), list.length - 1) };
}
const zones = table(), admins = table();
const round = (s) => Math.round(Number(s) * 100) / 100; // 0.01° is about 1 km

const rows = read("cities15000.txt")
  // Columns: see readme.txt at the same address.
  .filter((c) => c[6] === "P" && !["PPLH", "PPLQ", "PPLW"].includes(c[7]) && c[17])
  .sort((a, b) => Number(b[14]) - Number(a[14]) || Number(a[0]) - Number(b[0]))
  .map((c) => [c[1], c[2] === c[1] ? "" : c[2], c[8], admins.at(adminName.get(`${c[8]}.${c[10]}`) ?? ""), round(c[4]), round(c[5]), zones.at(c[17])]);

const out = path.join(path.dirname(fileURLToPath(import.meta.url)), "../web/public/data/cities.json");
fs.mkdirSync(path.dirname(out), { recursive: true });
fs.writeFileSync(out, JSON.stringify({ zones: zones.list, admins: admins.list, rows }) + "\n");
console.log(`${rows.length} cities, ${zones.list.length} time zones -> ${out}`);
