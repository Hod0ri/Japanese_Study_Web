// 날짜·글자·저장소·발음 도우미
import { app, data, toast } from './state.svelte';
import type { Seg, Word } from './types';

// ---------- 날짜 ----------
const KN = ['', '一', '二', '三', '四', '五', '六', '七', '八', '九', '十'];
export const kanjiNum = (n: number): string => (n <= 10 ? KN[n] : n < 20 ? '十' + KN[n - 10] : KN[Math.floor(n / 10)] + '十' + KN[n % 10]);
export function jpDate(d: string) {
  const [, m, day] = d.split('-').map(Number);
  const wd = '月火水木金土日'[(new Date(d + 'T00:00:00Z').getUTCDay() + 6) % 7];
  return `${kanjiNum(m)}月${kanjiNum(day)}日 ${wd}曜日`;
}
export function koDate(d: string) {
  const [, m, day] = d.split('-').map(Number);
  const wd = '월화수목금토일'[(new Date(d + 'T00:00:00Z').getUTCDay() + 6) % 7];
  return `${m}월 ${day}일 (${wd})`;
}
/** 그 주의 목요일이 속한 달 기준 (11/30~12/6 → 12월 1주차) */
export function weekLabel(monday: string) {
  const thu = new Date(Date.parse(monday + 'T00:00:00Z') + 3 * 864e5);
  return `${thu.getUTCMonth() + 1}월 ${Math.floor((thu.getUTCDate() - 1) / 7) + 1}주차`;
}
export function weekNo(monday: string) {
  const t = new Date(monday + 'T00:00:00Z');
  const jan1 = new Date(Date.UTC(t.getUTCFullYear(), 0, 1));
  return Math.floor((t.getTime() - jan1.getTime()) / 864e5 / 7) + 1;
}

// ---------- 글자 ----------
/** 단어 표시: 접사는 ～를 붙여서 */
export const wordText = (w: Word) => (w.aff === 'suf' && !w.t.startsWith('～') ? '～' + w.t : w.aff === 'pre' ? w.t + '～' : w.t);
export const kanjiChars = (ids: number[], max = 99) =>
  ids
    .slice(0, max)
    .map((i) => data.K.get(i)?.c || '')
    .join('') + (ids.length > max ? '…' : '');
export const isLearned = (id: number) => {
  const p = app.progress?.[id];
  return !!p && p[0] >= 2 && p[1] >= 2;
};
export const sentenceKana = (seg: Seg[]) => seg.map((s) => s.r || s.t || '').join('');
export const okuri = (s: string) => s.replace('.', '・');
/** 음독 표기: 설정이 히라가나면 가타카나를 히라가나로 (app.user 를 읽으므로 화면에서 바로 반영된다) */
export const onKana = (s: string) => (app.user?.onKana === 'hira' ? s.replace(/[ァ-ヶ]/g, (c) => String.fromCharCode(c.charCodeAt(0) - 0x60)) : s);
export const gradeName = (g: number) => (g === 8 ? '중학' : `${g}학년`);

// ---------- 저장 (localStorage를 못 쓰는 환경에서도 죽지 않게) ----------
export const store = {
  get<T>(k: string): T | null {
    try {
      return JSON.parse(localStorage.getItem(k) || 'null') as T | null;
    } catch {
      return null;
    }
  },
  set(k: string, v: unknown) {
    try {
      localStorage.setItem(k, JSON.stringify(v));
    } catch {}
  },
  del(k: string) {
    try {
      localStorage.removeItem(k);
    } catch {}
  },
};

// ---------- 발음 (Web Speech API) ----------
let jaVoice: SpeechSynthesisVoice | null = null;
const hasTts = typeof window !== 'undefined' && 'speechSynthesis' in window;
if (hasTts) {
  const pick = () => {
    jaVoice = speechSynthesis.getVoices().find((v) => v.lang?.toLowerCase().startsWith('ja')) || null;
  };
  pick();
  speechSynthesis.addEventListener?.('voiceschanged', pick);
}
export function speak(text: string) {
  if (!hasTts) return toast('이 브라우저는 발음 듣기를 지원하지 않아요.');
  speechSynthesis.cancel();
  const u = new SpeechSynthesisUtterance(text);
  u.lang = 'ja-JP';
  if (jaVoice) u.voice = jaVoice;
  u.rate = 0.9;
  speechSynthesis.speak(u);
}

/**
 * 획순: 글자의 획 경로(SVG path d, 109×109 좌표) 목록. KanjiVG (CC BY-SA 3.0)
 * 글자들은 묶음 파일(/strokes/kana.json, k00~k23.json)에 들어 있다 — tools/strokes_pack.py 와 같은 규칙
 * 묶음은 한 번만 받는다(실패하면 다음에 다시 받는다).
 */
const STROKE_BUCKETS = 24;
const packCache = new Map<string, Promise<Record<string, string[]>>>();
export async function strokePaths(ch: string): Promise<string[]> {
  const cp = ch.codePointAt(0) || 0;
  const name = cp < 0x4e00 ? 'kana' : `k${String(cp % STROKE_BUCKETS).padStart(2, '0')}`;
  let p = packCache.get(name);
  if (!p) {
    p = fetch(`/strokes/${name}.json`).then((r) => {
      if (!r.ok) throw new Error('획순 데이터를 불러오지 못했어요.');
      return r.json() as Promise<Record<string, string[]>>;
    });
    p.catch(() => packCache.delete(name));
    packCache.set(name, p);
  }
  const paths = (await p)[cp.toString(16).padStart(5, '0')];
  if (!paths?.length) throw new Error(`획순 데이터 없음: ${ch}`);
  return paths;
}

/** catch 로 받은 값의 안내 문구 */
export const errMsg = (e: unknown) => (e instanceof Error ? e.message : '문제가 생겼어요.');
