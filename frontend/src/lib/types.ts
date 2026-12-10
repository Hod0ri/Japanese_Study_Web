// 서버(Go) 응답의 모양. 백엔드의 응답을 바꾸면 여기도 같이 바꾼다.

// ---------- 콘텐츠 (/api/content) ----------
export interface Seg {
  t?: string; // 글자 (빈칸이면 없음)
  r?: string; // 후리가나 (한자 조각)
  k?: number[]; // 들어 있는 상용한자 id
  hl?: boolean; // 단어 자리 강조
  blank?: boolean; // 빈칸
}
export interface Sentence {
  seg: Seg[];
  ko: string;
}
export interface KWord {
  t: string;
  r: string;
  ko: string;
  flag: string;
  rt: string;
}
export interface ReadEx {
  t: string;
  r: string;
  ko: string;
  eum: string;
  at: [number, number] | null;
}
export interface Reading {
  key: string;
  type: 'on' | 'kun';
  tier: 1 | 2 | 3;
  okuri: string;
  kana: string;
  ex: ReadEx[];
}
export interface Kanji {
  id: number;
  c: string;
  grade: number;
  lesson: number;
  theme: number;
  hun: string[];
  coreOn: string;
  coreKun: string;
  kunOkuri: string;
  on: string[];
  kun: string[];
  strokes: number;
  jlpt: number;
  freq: number;
  variant: string;
  mnemonic: string;
  parts: string[];
  similar: number[];
  words: KWord[];
  sentences: Sentence[];
  readings: Reading[];
  core: string[];
  study: string[];
  extraWords: KWord[];
}
export interface Word {
  id: number;
  t: string;
  r: string;
  lv: number;
  fq: number;
  alt: string[];
  aff: '' | 'suf' | 'pre' | 'mid';
  suru: boolean;
  ko: string;
  kanji: number[];
  kana: boolean;
  writable: boolean;
  ex: Sentence[];
}
export interface Lesson {
  id: number;
  grade: number;
  title: string;
  kanji: number[];
}
export interface Theme {
  id: number;
  code: string;
  k: string;
  title: string;
  kanji: number[];
}
export interface GradeInfo {
  grade: number;
  total: number;
  ready: number;
}
export interface Content {
  lessons: Lesson[];
  kanji: Kanji[];
  themes: Theme[];
  grades: GradeInfo[];
  words: Word[];
}

// ---------- 사용자 ----------
export interface User {
  id: number;
  login: string | null;
  nickname: string;
  role: 'user' | 'admin' | 'guest';
  mustChange: boolean;
  tz: string;
  goal: 'light' | 'normal' | 'hard';
  furigana: 'all' | 'hide_learned';
  autoplay: boolean;
  onKana: 'kata' | 'hira';
  writing: boolean;
  dailySets: number;
  wordDaily: number;
}
export interface UserRes {
  user: User | null;
}

/** 한자 진행: [뜻 단계, 핵심 읽기 최저 단계, 틀린 수, {읽기: 단계}] */
export type KProgress = Record<string, [number, number, number, Record<string, number>]>;
/** 단어 진행: [뜻, 읽기, 쓰기, 틀린 수, 익힘(0/1)] */
export type WProgress = Record<string, [number, number, number, number, number]>;

// ---------- 문제 ----------
export type Why = 'yesterday' | 'wrong' | 'due' | 'old';
interface QBase {
  card: string;
  choices: string[];
  answer: number;
  why?: Why;
  n?: number;
  notes?: { r: string; ko: string }[];
}
export interface KanjiQ extends QBase {
  type: 'meaning' | 'kanji' | 'reading' | 'pick' | 'cloze' | 'trace' | 'write';
  kanji: number;
  prompt: {
    c?: string;
    hun?: string;
    reads?: string[];
    word?: string;
    ko?: string;
    hl?: number;
    key?: string;
    rtype?: 'on' | 'kun';
    okuri?: string;
    seg?: Seg[];
  };
}
export interface WordQ extends QBase {
  type: 'wmeaning' | 'wword' | 'wreading' | 'wcloze' | 'wtrace' | 'wwrite';
  word: number;
  chars?: string[];
  prompt: { t?: string; r?: string; ko?: string; seg?: Seg[] };
}
export type Question = KanjiQ | WordQ;
export type QResult = { kanji: number; card: string; ok: boolean } | { word: number; card: string; ok: boolean };

// ---------- 오늘의 세트 ----------
export interface RevItem {
  k: number;
  why: Why;
  n?: number;
}
export interface SetLesson {
  id: number;
  grade?: number;
  theme?: number;
  title: string;
  no?: number;
  kanji: number[];
  label: string;
}
export interface SetsInfo {
  target: number;
  done: number;
  ask: boolean;
  max: number;
}
export type Step = 'review' | 'lesson' | 'preview' | 'done';
export interface Summary {
  streak: number;
  best: number;
  freezes: number;
  seconds: number;
  reviewCorrect: number;
  reviewTotal: number;
  lesson: SetLesson | null;
  preview: SetLesson | null;
  tomorrow: RevItem[];
  badges?: { id: string; name: string }[];
}
export interface Today {
  date: string;
  step: Step;
  review: RevItem[];
  reviewQuestions: Question[];
  lesson: SetLesson | null;
  lessonQuiz: Question[];
  preview: SetLesson | null;
  reviewCorrect: number;
  reviewTotal: number;
  sets: SetsInfo;
  summary?: Summary;
}
export interface StepRes {
  step: Step;
  summary: Summary | null;
}

export interface ExamStatus {
  state: 'closed' | 'open' | 'running' | 'done' | 'ineligible' | 'guest';
  week: string;
  dday: number;
  scopeCount: number;
  learnedCount: number;
  examId: number | null;
  grade: string | null;
  score: number | null;
  total: number | null;
  lastGrade: string | null;
}
export interface Home {
  date: string;
  weekday: number;
  streak: { n: number; best: number; freezes: number };
  set: {
    step: Step;
    review: number[];
    reviewYesterday: number;
    reviewWrong: number;
    reviewDue: number;
    lesson: SetLesson | null;
    preview: SetLesson | null;
    sets: SetsInfo;
  };
  exam: ExamStatus;
  path: {
    stage: 'basic' | 'advanced';
    theme: { id: number; k: string; title: string; learned: number; total: number } | null;
    grade: number;
    learned: number;
    total: number;
    g12: number;
    need: number;
  };
  mascot: { kanji: number } | null;
}

// ---------- 추가 학습 ----------
export interface ExtraInfo {
  open: boolean;
  lesson: { label: string; kanji: number[] } | null;
  review: number;
  extraToday: number;
  sets: SetsInfo;
}
export interface ExtraLessonRes {
  lesson: { id: number; label: string; kanji: number[] };
  quiz: Question[];
}
export interface ExtraReviewRes {
  review: RevItem[];
  questions: Question[];
}

// ---------- 단어 세트 ----------
export interface WRevItem {
  w: number;
  why: Why;
  n?: number;
}
export interface Level {
  lv: number;
  total: number;
  learned: number;
  learning: number;
}
export interface WordSetInfo {
  date: string;
  step: 'review' | 'learn' | 'done';
  review: WRevItem[];
  words: number[];
  learned: number[];
  daily: number;
  more: boolean;
}
export interface WordToday extends WordSetInfo {
  reviewQuestions: Question[];
  todo: number[];
  learnQuiz: Question[];
  summary: { reviewCorrect: number; reviewTotal: number; learned: number[]; seconds: number } | null;
}
export interface WordHome extends WordSetInfo {
  levels: Level[];
}

// ---------- 학습 경로 ----------
export type KState = 'new' | 'learning' | 'learned';
export interface PathRes {
  grades: {
    grade: number;
    total: number;
    learned: number;
    lessons: { id: number; no: number; title: string; kanji: number[]; status: 'done' | 'current' | 'next' }[];
  }[];
  state: Record<string, KState>;
  unlock: { learned: number; need: number; passes: number; needPasses: number; unlocked: boolean };
  themes: (Theme & { learned: number })[];
  current: number;
  chosen: number;
  grades2: GradeInfo[];
}

// ---------- 기록 ----------
export interface DayRec {
  date: string;
  answered: number;
  goal_met: number;
  freeze_used: number;
}
export interface ExamRow {
  id: number;
  week: string;
  score: number;
  total: number;
  grade: string;
}
export interface Records {
  date: string;
  from: string;
  days: DayRec[];
  streak: { n: number; best: number; freezes: number };
  learned: { grade: number; n: number; total: number }[];
  wrong: { k: number; n: number }[];
  exams: ExamRow[];
  badges: { id: string; name: string; at: number }[];
  allBadges: Record<string, string>;
}

// ---------- 시험 ----------
export interface ExamHubRes {
  weekly: ExamStatus;
  history: ExamRow[];
  runningMock: number | null;
  scopes: { thisweek: number; lastweek: number; all: number; wrong: number };
}
export type ExamItem = KanjiQ & { no: number; sec: number };
export interface Area {
  sec: number;
  label: string;
  score: number;
  total: number;
}
export interface Exam {
  id: number;
  kind: 'weekly' | 'mock';
  week: string | null;
  scope: { type: string; count: number };
  status: 'open' | 'submitted';
  deadline: number;
  started: number;
  serverNow: number;
  total: number;
  sections: { sec: number; type: string; label: string; jp: string; ko: string; from: number; to: number }[];
  answers: Record<string, number>;
  items: ExamItem[];
  result?: {
    score: number;
    total: number;
    grade: 'S' | 'A' | 'B' | 'C' | 'D';
    areas: Area[];
    comment: string | null;
    marks: { no: number; ok: boolean }[];
    wrong: number[];
    prev: { grade: string; score: number; total: number } | null;
    seconds: number;
  };
}

// ---------- 관리자 ----------
export interface AdminUser {
  id: number;
  login: string | null;
  nickname: string;
  role: User['role'];
  joined: string;
  lastStudy: string | null;
  status: 'ok' | 'locked' | 'must_change';
}
export interface AdminUsers {
  total: number;
  page: number;
  size: number;
  users: AdminUser[];
}
export interface AdminStats {
  members: number;
  guests: number;
  doneToday: number;
  locked: number;
  mustChange: number;
}
export interface ContentReport {
  files: { file: string; source: 'base' | 'patch'; applied: number; errors: { line: number; c: string; msg: string }[] }[];
  total: number;
  words: number;
  ready: number;
  grades: GradeInfo[];
  loadedAt: string;
}
