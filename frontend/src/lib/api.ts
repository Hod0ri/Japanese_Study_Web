// 서버 API와 콘텐츠 불러오기
import { app, data } from './state.svelte';
import type { Content, KProgress, User, WProgress } from './types';

export class ApiError extends Error {
  status: number;
  code?: string;
  constructor(status: number, body: { error?: string; code?: string } | null) {
    super(body?.error || '문제가 생겼어요.');
    this.status = status;
    this.code = body?.code;
  }
}

/** API 호출. T 는 응답 모양 (lib/types.ts) */
export async function api<T = { ok: boolean }>(method: 'GET' | 'POST' | 'PUT' | 'PATCH' | 'DELETE', path: string, body?: unknown): Promise<T> {
  const res = await fetch(path, {
    method,
    headers: { 'content-type': 'application/json', 'x-requested-with': 'kanji' },
    body: body ? JSON.stringify(body) : undefined,
    credentials: 'same-origin',
  });
  let out: unknown = {};
  try {
    out = await res.json();
  } catch {}
  if (!res.ok) {
    const e = out as { error?: string; code?: string };
    if (res.status === 401 && !path.startsWith('/api/auth/')) {
      app.user = null;
      location.hash = '#/login';
    }
    if (e?.code === 'must_change') location.hash = '#/first-password';
    throw new ApiError(res.status, e);
  }
  return out as T;
}

export async function loadContent() {
  if (data.content) return;
  const res = await fetch('/api/content', { credentials: 'same-origin' });
  const c = (await res.json()) as Content;
  // 서버는 빈 값(빈 배열·빈 문자열)을 빼고 보낸다 → 여기서 채운다
  const ARR = ['hun', 'on', 'kun', 'parts', 'similar', 'words', 'sentences', 'readings', 'core', 'study', 'extraWords'] as const;
  const STR = ['coreOn', 'coreKun', 'kunOkuri', 'variant', 'mnemonic'] as const;
  for (const k of c.kanji) {
    for (const f of ARR) (k as unknown as Record<string, unknown[]>)[f] ||= [];
    for (const f of STR) k[f] ||= '';
    for (const x of k.readings) {
      x.ex ||= [];
      x.okuri ||= '';
      for (const e of x.ex) {
        e.ko ||= '';
        e.eum ||= '';
      }
    }
    for (const w of k.words) w.flag ||= '';
  }
  for (const t of c.themes || []) t.kanji ||= [];
  for (const l of c.lessons) l.kanji ||= [];
  c.words ||= [];
  for (const w of c.words) {
    w.alt ||= [];
    w.kanji ||= [];
    w.ex ||= [];
    w.aff ||= '';
    w.suru ||= false;
    w.kana ||= false;
    w.writable ||= false;
  }
  data.content = c;
  data.W = new Map(c.words.map((w) => [w.id, w]));
  data.K = new Map(c.kanji.map((k) => [k.id, k]));
  data.L = new Map(c.lessons.map((l) => [l.id, l]));
}

export async function loadProgress() {
  if (!app.user) return;
  app.progress = (await api<{ cards: KProgress }>('GET', '/api/progress')).cards;
}
export async function loadWordProgress() {
  if (!app.user) return;
  app.wprogress = (await api<{ cards: WProgress }>('GET', '/api/words/progress')).cards;
}

/** 음독 표기 바꾸기 (화면 즉시 반영 + 서버 저장) */
export async function setOnKana(v: User['onKana'], onError?: (msg: string) => void) {
  if (!app.user) return;
  app.user.onKana = v;
  try {
    await api('PATCH', '/api/me/settings', { onKana: v });
  } catch (e) {
    onError?.((e as Error).message);
  }
}
