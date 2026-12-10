// 단어 세트 시나리오: 날짜를 하루씩 옮기며 단어 세트(복습→새 단어→완료)와 더 배우기, 설정을 검증한다.
// 사용법: node tools/words_scenario.mjs
import { spawn } from 'node:child_process';
import fs from 'node:fs';
import assert from 'node:assert/strict';

const DIR = '/tmp/kanji-wscenario';
fs.rmSync(DIR, { recursive: true, force: true });
fs.mkdirSync(DIR, { recursive: true });
const DB = DIR + '/k.db';
const PORT = 8127;
let cookie = '';

async function withServer(offset, fn) {
  const p = spawn(process.env.SERVER_BIN || '../backend/kanji', [], {
    env: { ...process.env, CONTENT_DIR: process.env.CONTENT_DIR || '../backend/content', WEB_DIR: '/nonexistent', PORT: String(PORT), DB_FILE: DB, COOKIE_SECURE: 'false', ADMIN_ID: 'admin', ADMIN_PASSWORD: 'admin1234', DEV_TIME_OFFSET_DAYS: String(offset) },
    stdio: ['ignore', 'pipe', 'pipe'],
  });
  let log = '';
  p.stdout.on('data', (d) => (log += d));
  p.stderr.on('data', (d) => (log += d));
  for (let i = 0; i < 60 && !log.includes('http://'); i++) await new Promise((r) => setTimeout(r, 100));
  try { await fn(); } finally { p.kill(); await new Promise((r) => p.on('exit', r)); }
  if (/Error|오류:|panic/.test(log)) { console.log(log); throw new Error('server error log'); }
  return log;
}
async function api(method, path, body) {
  const res = await fetch(`http://localhost:${PORT}${path}`, {
    method,
    headers: { 'content-type': 'application/json', 'x-requested-with': 'kanji', cookie },
    body: body ? JSON.stringify(body) : undefined,
  });
  const sc = res.headers.get('set-cookie');
  if (sc) cookie = sc.split(';')[0];
  return { status: res.status, data: await res.json().catch(() => ({})) };
}
const ans = (qs, rate) => qs.map((x, i) => ({ word: x.word, card: x.card, ok: (i * 7) % 10 < rate * 10 }));

function checkQuestion(q) {
  assert.ok(q.word && q.card && q.type, JSON.stringify(q));
  if (q.type === 'wtrace' || q.type === 'wwrite') { assert.ok(q.chars.length > 0); return; }
  assert.equal(new Set(q.choices).size, q.choices.length, '보기 중복 ' + JSON.stringify(q));
  assert.ok(q.choices.length >= 3, '보기 부족 ' + JSON.stringify(q));
  assert.ok(q.answer >= 0 && q.answer < q.choices.length);
  if (q.type === 'wcloze') assert.ok(q.prompt.seg.some((s) => s.blank));
}

async function day(offset, label, rate = 0.8, more = false) {
  const log = await withServer(offset, async () => {
    let t = (await api('GET', '/api/words/today')).data;
    const out = [label, `step=${t.step}`, `review=${t.review.length}/${t.reviewQuestions.length}q`, `new=${t.todo.length}`];
    t.reviewQuestions.forEach(checkQuestion);
    t.learnQuiz.forEach(checkQuestion);
    if (t.step === 'review') {
      const r = await api('POST', '/api/words/step', { step: 'review', results: ans(t.reviewQuestions, rate) });
      assert.equal(r.status, 200, JSON.stringify(r.data));
      t = r.data;
    }
    if (t.step === 'learn') {
      const types = [...new Set(t.learnQuiz.map((q) => q.type))].join(',');
      const r = await api('POST', '/api/words/step', { step: 'learn', words: t.todo, results: ans(t.learnQuiz, 0.9) });
      assert.equal(r.status, 200, JSON.stringify(r.data));
      t = r.data;
      out.push(`learned=${t.learned.length}`, `types=${types}`);
    }
    assert.equal(t.step, 'done');
    if (more) {
      const m = await api('POST', '/api/words/more');
      assert.equal(m.status, 200, JSON.stringify(m.data));
      assert.equal(m.data.step, 'learn');
      const r = await api('POST', '/api/words/step', { step: 'learn', words: m.data.todo, results: ans(m.data.learnQuiz, 1) });
      assert.equal(r.status, 200);
      out.push(`more→learned=${r.data.learned.length}`);
    }
    const home = (await api('GET', '/api/words/home')).data;
    out.push('levels=' + home.levels.map((l) => `N${l.lv}:${l.learned}/${l.learning}/${l.total}`).join(' '));
    console.log(out.join(' '));
  });
  return log;
}

const first = await withServer(0, async () => {
  let r = await api('POST', '/api/auth/guest');
  assert.equal(r.status, 200);
  // 설정: 하루 단어 수 검증
  r = await api('PATCH', '/api/me/settings', { wordDaily: 21 });
  assert.equal(r.status, 400);
  r = await api('PATCH', '/api/me/settings', { wordDaily: 0 });
  assert.equal(r.status, 400);
  r = await api('GET', '/api/me');
  assert.equal(r.data.user.wordDaily, 5, '기본 5개');
  // 단계 순서 어기기
  r = await api('POST', '/api/words/step', { step: 'review', results: [] });
  assert.equal(r.status, 400);
});
console.log(first.split('\n').find((l) => l.includes('단어')));
await day(0, 'D1', 0.8);
await day(1, 'D2', 0.6);
await withServer(2, async () => {
  const r = await api('PATCH', '/api/me/settings', { wordDaily: 12 });
  assert.equal(r.status, 200);
});
await day(2, 'D3(12개)', 0.8, true);
for (let d = 3; d < 10; d++) await day(d, `D${d + 1}`, 0.85);
// 하루 건너뛰어도 세트가 만들어진다
await day(12, 'D13', 0.9);
await withServer(12, async () => {
  const r = await api('GET', '/api/words/progress');
  const learned = Object.values(r.data.cards).filter((c) => c[4]).length;
  console.log('진행 카드', Object.keys(r.data.cards).length, '익힘', learned);
  assert.ok(learned > 10);
  const rec = await api('GET', '/api/home');
  console.log('스트릭', rec.data.streak.n);
  assert.ok(rec.data.streak.n >= 1);
});
console.log('단어 시나리오 통과');
