// 문제 종류·보기 모양·발음할 글
import { K, W } from './state.svelte';
import type { Question, WordQ, KanjiQ } from './types';

const WTYPES = new Set(['wmeaning', 'wword', 'wreading', 'wcloze', 'wtrace', 'wwrite']);
export const isWordQ = (q: Question): q is WordQ => WTYPES.has(q.type);
export const isKanjiQ = (q: Question): q is KanjiQ => !WTYPES.has(q.type);
export const isWriteQ = (q: Question) => ['trace', 'write', 'wtrace', 'wwrite'].includes(q.type);
export type PadMode = 'trace' | 'write';
export const writeMode = (q: Question): PadMode => (q.type === 'trace' || q.type === 'wtrace' ? 'trace' : 'write');
/** 보기 글자 모양: 한자 / 가나 / 한국어 */
export const choiceClass = (q: Question) =>
  q.type === 'kanji' || q.type === 'cloze' ? 'kanji' : ['reading', 'pick', 'wword', 'wreading', 'wcloze'].includes(q.type) ? 'kana' : '';
export const TYPE_LABEL: Record<Question['type'], string> = {
  meaning: '뜻 고르기',
  kanji: '한자 고르기',
  reading: '읽기 고르기',
  pick: '읽기로 단어 고르기',
  cloze: '문장 빈칸',
  trace: '따라 쓰기',
  write: '보고 쓰기',
  wmeaning: '단어 뜻 고르기',
  wword: '뜻에 맞는 단어',
  wreading: '단어 읽기',
  wcloze: '문장 빈칸',
  wtrace: '단어 따라 쓰기',
  wwrite: '단어 보고 쓰기',
};

export function speakText(q: Question): string {
  if (isWordQ(q)) return W(q.word).r;
  const k = K(q.kanji);
  if (q.type === 'reading') return q.choices[q.answer];
  if (q.type === 'pick') return q.notes?.[q.answer]?.r || k.c;
  const x = k.readings[0];
  return x?.ex[0]?.r || x?.kana || k.c;
}

/** 문제 위의 칩 */
export interface Chip {
  cls: string;
  text: string;
}
/** 복습 문제 위의 이유 칩 */
export const whyChip = (q: Question, labels: { yesterday?: string; due?: string } = {}): Chip =>
  q.why === 'yesterday'
    ? { cls: 'blue', text: labels.yesterday || '어제 학습' }
    : q.why === 'wrong'
      ? { cls: 'pink', text: `오답 ${q.n}회` }
      : q.why === 'due' && labels.due
        ? { cls: '', text: labels.due }
        : q.why === 'old'
          ? { cls: '', text: '오랜만' }
          : { cls: '', text: '다시 보기' };
