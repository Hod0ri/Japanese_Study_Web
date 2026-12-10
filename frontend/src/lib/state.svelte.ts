// 앱 상태. 화면에 바로 반영돼야 하는 것만 $state 로 둔다.
// 콘텐츠(한자·단어 전체, 수 MB)는 바뀌지 않으므로 반응형으로 감싸지 않는다.
import type { Content, Kanji, KProgress, Lesson, User, Word, WProgress } from './types';

interface AppState {
  user: User | null;
  progress: KProgress | null; // 한자 카드 단계
  wprogress: WProgress | null; // 단어 카드 단계
  toast: string;
  toastOn: boolean;
}
export const app: AppState = $state({ user: null, progress: null, wprogress: null, toast: '', toastOn: false });

/** 콘텐츠: content(원본), K 한자 id → 한자, W 단어 id → 단어, L 레슨 id → 레슨
 *  처음 한 번 채운 뒤 바뀌지 않으므로 반응형 Map(SvelteMap)이 필요 없다 */
/* eslint-disable svelte/prefer-svelte-reactivity */
export const data: { content: Content | null; K: Map<number, Kanji>; W: Map<number, Word>; L: Map<number, Lesson> } = {
  content: null,
  K: new Map(),
  W: new Map(),
  L: new Map(),
};
/* eslint-enable svelte/prefer-svelte-reactivity */

/** 로그인한 사용자 (로그인 화면 밖의 화면에서만 쓴다: 라우터가 로그인을 먼저 확인한다) */
export function me(): User {
  if (!app.user) throw new Error('로그인이 필요해요.');
  return app.user;
}
/** 불러온 콘텐츠 (앱은 콘텐츠를 불러온 뒤에 화면을 그린다) */
export function content(): Content {
  if (!data.content) throw new Error('콘텐츠를 아직 불러오지 않았어요.');
  return data.content;
}
/** 한자·단어 찾기 (콘텐츠에 없는 id 는 서버가 보내지 않는다) */
export const K = (id: number): Kanji => data.K.get(id) as Kanji;
export const W = (id: number): Word => data.W.get(id) as Word;

let toastTimer = 0;
export function toast(msg: string) {
  app.toast = msg;
  app.toastOn = true;
  clearTimeout(toastTimer);
  toastTimer = window.setTimeout(() => (app.toastOn = false), 2600);
}

/** 화면 이동. 같은 주소면 다시 그린다 */
export function go(hash: string) {
  if (location.hash === hash) window.dispatchEvent(new HashChangeEvent('hashchange'));
  else location.hash = hash;
}
