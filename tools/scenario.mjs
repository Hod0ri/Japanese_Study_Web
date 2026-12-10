// 시나리오 테스트: 날짜를 옮겨 가며 서버를 띄우고 실제 API 흐름을 검증한다.
// 사용법: node tools/scenario.mjs
import { spawn } from 'node:child_process';
import fs from 'node:fs';
import assert from 'node:assert/strict';

const DB = '/tmp/kanji-scenario/k.db';
fs.rmSync('/tmp/kanji-scenario', { recursive: true, force: true });
const PORT = 8123;
let jar = {};

const seoulDay = new Date(Date.now() + 9 * 3600e3).getUTCDay(); // 0=일 … 4=목
const BASE = (4 - seoulDay + 7) % 7;
async function withServer(offset, fn) {
  const p = spawn(process.env.SERVER_BIN || '../backend/kanji', [], {
    env: { ...process.env, CONTENT_DIR: process.env.CONTENT_DIR || '../backend/content', WEB_DIR: '/nonexistent', PORT: String(PORT), DB_FILE: DB, COOKIE_SECURE: 'false', ADMIN_ID: 'admin', ADMIN_PASSWORD: 'admin1234', DEV_TIME_OFFSET_DAYS: String(offset + BASE) },
    stdio: ['ignore', 'pipe', 'pipe'],
  });
  let log = '';
  p.stdout.on('data', (d) => (log += d));
  p.stderr.on('data', (d) => (log += d));
  for (let i = 0; i < 50 && !log.includes('http://'); i++) await new Promise((r) => setTimeout(r, 100));
  try { await fn(); } finally { p.kill(); await new Promise((r) => p.on('exit', r)); }
  if (/Error|오류:|panic/.test(log)) { console.log(log); throw new Error('server error log'); }
}

async function api(who, method, path, body) {
  const res = await fetch(`http://localhost:${PORT}${path}`, {
    method,
    headers: { 'content-type': 'application/json', 'x-requested-with': 'kanji', cookie: jar[who] || '' },
    body: body ? JSON.stringify(body) : undefined,
  });
  const sc = res.headers.get('set-cookie');
  if (sc) jar[who] = sc.split(';')[0];
  const data = await res.json().catch(() => ({}));
  return { status: res.status, data };
}

const answerAll = (qs, rate = Number(process.env.RATE || 0.75)) => qs.map((x, i) => ({ kanji: x.kanji, card: x.card, ok: (i * 7) % 10 < rate * 10 }));

async function doSet(who, label) {
  let t = (await api(who, 'GET', '/api/today')).data;
  const log = [label, `step=${t.step}`, `review=${t.reviewQuestions.length}`];
  if (t.step === 'review') {
    const r = await api(who, 'POST', '/api/today/step', { step: 'review', results: answerAll(t.reviewQuestions) });
    assert.equal(r.status, 200, JSON.stringify(r.data));
    t = (await api(who, 'GET', '/api/today')).data;
  }
  if (t.step === 'lesson') {
    const r = await api(who, 'POST', '/api/today/step', { step: 'lesson', results: t.lessonQuiz.map((x) => ({ kanji: x.kanji, card: x.card, ok: true })) });
    assert.equal(r.status, 200, JSON.stringify(r.data));
    t = (await api(who, 'GET', '/api/today')).data;
  }
  if (t.step === 'preview') {
    const r = await api(who, 'POST', '/api/today/step', { step: 'preview', results: [] });
    assert.equal(r.status, 200);
    log.push(`streak=${r.data.summary.streak}`, `badges=${r.data.summary.badges.map((b) => b.id).join(',')}`, `tomorrow=${r.data.summary.tomorrow.length}`);
  }
  console.log(log.join(' '));
}

// 오늘 이후 가장 가까운 목요일(오늘 포함)을 D0으로 잡는다 (서울 시간 기준)
await withServer(0, async () => {
  let r = await api('u', 'POST', '/api/auth/guest');
  assert.equal(r.data.user.role, 'guest');
  await doSet('u', 'D0 게스트');
  r = await api('u', 'POST', '/api/auth/signup', { login: 'hanako01', nickname: '하나코', password: 'abcd1234' });
  assert.equal(r.status, 200, JSON.stringify(r.data));
  assert.equal(r.data.user.role, 'user');
  const home = (await api('u', 'GET', '/api/home')).data;
  assert.equal(home.set.step, 'done', '게스트 기록이 가입 후에도 남아야 함');
  assert.equal(home.streak.n, 1);
  r = await api('u', 'POST', '/api/auth/signup', { login: 'hanako01', nickname: 'x', password: 'abcd1234' });
  assert.equal(r.status, 400);
  r = await api('u', 'POST', '/api/exam/weekly/start');
  assert.equal(r.status, 400, '평일에는 주간 시험 불가');
});
await withServer(1, async () => { await doSet('u', 'D1 금'); });
await withServer(2, async () => {
  await doSet('u', 'D2 토');
  const hub = (await api('u', 'GET', '/api/exam')).data;
  console.log('시험 탭', JSON.stringify(hub.weekly), JSON.stringify(hub.scopes));
  assert.equal(hub.weekly.state, 'open');
  const st = await api('u', 'POST', '/api/exam/weekly/start');
  const id = st.data.id;
  let ex = (await api('u', 'GET', `/api/exam/${id}`)).data;
  assert.equal(ex.items.length, 50);
  assert.ok(ex.items.every((i) => i.answer === undefined), '응시 중에는 정답을 보내지 않음');
  const answers = {};
  ex.items.forEach((i, n) => (answers[i.no] = n % 6 === 0 ? 3 : 0));
  await api('u', 'PUT', `/api/exam/${id}/answers`, { answers: { 1: 2 } });
  ex = (await api('u', 'POST', `/api/exam/${id}/submit`, { answers })).data;
  console.log('주간 시험 결과', ex.result.score, ex.result.grade, ex.result.comment, JSON.stringify(ex.result.areas));
  assert.equal(ex.status, 'submitted');
  const again = await api('u', 'POST', '/api/exam/weekly/start');
  assert.equal(again.data.id, id, '주 1회');
  const mock = await api('u', 'POST', '/api/exam/mock/start', { scope: 'all', count: 10, timer: true });
  assert.equal(mock.status, 200, JSON.stringify(mock.data));
  const mex = (await api('u', 'GET', `/api/exam/${mock.data.id}`)).data;
  assert.equal(mex.items.length, 10);
  assert.ok(mex.deadline > 0);
  const msub = (await api('u', 'POST', `/api/exam/${mock.data.id}/submit`, { answers: {} })).data;
  assert.equal(msub.result.score, 0);
});
for (let d = 3; d <= 9; d++) await withServer(d, async () => { await doSet('u', `D${d}`); });
await withServer(10, async () => {
  const rec = (await api('u', 'GET', '/api/records')).data;
  console.log('기록', JSON.stringify(rec.streak), rec.days.length, '일', JSON.stringify(rec.learned), '배지', rec.badges.map((b) => b.id).join(','));
  const path = (await api('u', 'GET', '/api/path')).data;
  console.log('경로', JSON.stringify(path.unlock), path.grades[0].lessons.slice(0, 12).map((l) => l.status[0]).join(''));
  // 관리자 흐름
  let r = await api('a', 'POST', '/api/auth/login', { login: 'admin', password: 'admin1234' });
  assert.equal(r.data.user.role, 'admin');
  const list = (await api('a', 'GET', '/api/admin/users?q=hana')).data;
  assert.equal(list.users[0].login, 'hanako01');
  const reset = (await api('a', 'POST', `/api/admin/users/${list.users[0].id}/reset-password`)).data;
  r = await api('u', 'GET', '/api/home');
  assert.equal(r.status, 401, '초기화하면 기존 세션 만료');
  r = await api('u', 'POST', '/api/auth/login', { login: 'hanako01', password: reset.tempPassword });
  assert.equal(r.data.user.mustChange, true);
  r = await api('u', 'GET', '/api/home');
  assert.equal(r.data.code, 'must_change');
  r = await api('u', 'POST', '/api/auth/first-password', { password: 'newpass99' });
  assert.equal(r.status, 200);
  r = await api('u', 'GET', '/api/home');
  assert.equal(r.status, 200);
  for (let i = 0; i < 5; i++) await api('x', 'POST', '/api/auth/login', { login: 'hanako01', password: 'wrong1234' });
  r = await api('x', 'POST', '/api/auth/login', { login: 'hanako01', password: 'newpass99' });
  assert.equal(r.status, 423, '5회 실패 시 잠금');
  r = await api('a', 'GET', '/api/admin/users?filter=locked');
  assert.equal(r.data.users.length, 1);
  await api('a', 'POST', `/api/admin/users/${list.users[0].id}/unlock`);
  r = await api('x', 'POST', '/api/auth/login', { login: 'hanako01', password: 'newpass99' });
  assert.equal(r.status, 200);
  r = await api('u', 'GET', '/api/admin/users');
  assert.equal(r.status, 403);
  r = await fetch(`http://localhost:${PORT}/api/auth/logout`, { method: 'POST' });
  assert.equal(r.status, 403, 'x-requested-with 없는 요청 차단');
  console.log('관리자·로그인 잠금·임시 비밀번호 흐름 OK');
});
console.log('모든 시나리오 통과');
