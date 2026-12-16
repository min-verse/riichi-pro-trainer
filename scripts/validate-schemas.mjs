// Validates data/lessons/*.json, data/questions/*.json and data/glossary.json against the JSON
// Schemas in shared/schemas (draft 2020-12, strict).
//
//   cd riichi-pro-trainer/scripts && npm i ajv ajv-formats   (not committed)
//   node validate-schemas.mjs
//
// The semantic checks (ids, references, unlock chain, computed answers) are
// Go tests: cd riichi-pro-trainer/api && go test ./content/
import Ajv2020 from 'ajv/dist/2020.js';
import addFormats from 'ajv-formats';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const here = path.dirname(fileURLToPath(import.meta.url));
const schemas = path.join(here, '../shared/schemas');
const data = path.join(here, '../data');
const load = f => JSON.parse(fs.readFileSync(f, 'utf8'));

const ajv = new Ajv2020({ allErrors: true, strict: true });
addFormats(ajv);
ajv.addSchema(load(path.join(schemas, 'common.schema.json')));
const lesson = ajv.compile(load(path.join(schemas, 'lesson.schema.json')));
const quiz = ajv.compile(load(path.join(schemas, 'quiz-question.schema.json')));
const term = ajv.compile(load(path.join(schemas, 'glossary-term.schema.json')));

let bad = 0, n = 0;
const check = (validate, file, item) => {
  n++;
  if (!validate(item)) { bad++; console.log('FAIL', file, JSON.stringify(validate.errors)); }
};
const jsonFiles = dir => fs.existsSync(dir) ? fs.readdirSync(dir).filter(f => f.endsWith('.json')).map(f => path.join(dir, f)) : [];
for (const f of jsonFiles(path.join(data, 'lessons'))) check(lesson, f, load(f));
for (const f of jsonFiles(path.join(data, 'questions'))) load(f).forEach((q, i) => check(quiz, `${f}[${i}]`, q));
const gl = path.join(data, 'glossary.json');
if (fs.existsSync(gl)) load(gl).forEach((g, i) => check(term, `${gl}[${i}]`, g));
console.log(`${n} items checked, ${bad} failed`);
process.exit(bad ? 1 : 0);
