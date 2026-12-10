// 도트 캐릭터 (다루마): 16×16 픽셀 그림 + 하나의 타이머로 움직이는 살아 있는 표정
const BASE = [
  '....kkkkkkkk....',
  '..kkrrrrrrrrkk..',
  '.krrrrrrrrrrrrk.',
  '.krrwwwwwwwwrrk.',
  'krrwwwwwwwwwwrrk',
  'krrwkkwwwwkkwrrk',
  'krrwkkwwwwkkwrrk',
  'krrwpwwwwwwpwrrk',
  'krrwwwwkkwwwwrrk',
  '.krrwwwwwwwwrrk.',
  '.krrrrrrrrrrrrk.',
  'krrrrggggggrrrrk',
  'krrrrgwwwwgrrrrk',
  '.krrrggggggrrrk.',
  '..kkrrrrrrrrkk..',
  '....kkkkkkkk....',
];
export type Mood = 'normal' | 'happy' | 'sad';
export const MOODS: Record<string, Record<number, string>> = {
  happy: { 5: 'krrwwkwwwwkwwrrk', 6: 'krrwkwkwwkwkwrrk', 8: 'krrwwkwwwwkwwrrk', 9: '.krrwwkkkkwwrrk.' },
  sad: { 6: 'krrwwwwwwwwwwrrk', 7: 'krrwbwwwwwwpwrrk', 8: 'krrwwwkkkkwwwrrk', 9: '.krrwwkwwkwwrrk.' },
};
const PAL: Record<string, string> = { k: '#1F1F2A', r: '#C2412D', w: '#FFF6EC', p: '#E8A0B0', g: '#C08A1E', b: '#6FA3D8' };
// 프레임 변형: 눈 깜빡임·두리번·눈물
const FRAMES: Record<string, Record<number, string>> = {
  blink: { 5: 'krrwwwwwwwwwwrrk' },
  left: { 5: 'krrkkwwwwkkwwrrk', 6: 'krrkkwwwwkkwwrrk' },
  right: { 5: 'krrwwkkwwwwkkrrk', 6: 'krrwwkkwwwwkkrrk' },
  tear2: { 7: 'krrwwwwwwwwpwrrk', 8: 'krrwbwkkkkwwwrrk' },
  tear3: { 7: 'krrwwwwwwwwpwrrk' },
};

export function paint(c: HTMLCanvasElement, mood: string, frame: string) {
  const ctx = c.getContext('2d');
  if (!ctx) return;
  ctx.clearRect(0, 0, 16, 16);
  const f = FRAMES[frame] || {};
  const rows = BASE.map((r, i) => f[i] || MOODS[mood]?.[i] || r);
  rows.forEach((row, y) =>
    [...row].forEach((ch, x) => {
      if (PAL[ch]) {
        ctx.fillStyle = PAL[ch];
        ctx.fillRect(x, y, 1, 1);
      }
    }),
  );
}

const rnd = (a: number, b: number) => a + Math.random() * (b - a);

export function act(c: HTMLCanvasElement, name: 'hop' | 'wiggle' | 'poke') {
  c.classList.remove('m-hop', 'm-wiggle', 'm-poke');
  void c.offsetWidth; // 애니메이션 재시작
  c.classList.add('m-' + name);
}

// 화면에 있는 캐릭터들을 하나의 타이머로 움직인다
interface Live {
  c: HTMLCanvasElement;
  mood: Mood;
  frame: string;
  seq: string[] | null;
  until: number;
}
const LIVE = new Set<Live>();
let ticker = 0;
function tick() {
  if (document.hidden) return;
  const now = performance.now();
  for (const m of LIVE) {
    if (now < m.until) continue;
    if (m.frame) {
      m.frame = '';
      m.until = now + rnd(1800, 4200);
      paint(m.c, m.mood, '');
      continue;
    }
    if (m.mood === 'sad') {
      // 눈물이 또르르
      const seq = m.seq || ['tear2', 'tear3', ''];
      m.seq = seq;
      const fr = seq.shift() || '';
      paint(m.c, m.mood, fr);
      m.until = now + (fr ? 380 : rnd(1500, 3000));
      if (!seq.length) m.seq = null;
      continue;
    }
    const r = Math.random();
    if (m.mood === 'normal' && r < 0.25) {
      m.frame = Math.random() < 0.5 ? 'left' : 'right';
      m.until = now + rnd(600, 1100);
    } else if (r < 0.4) {
      act(m.c, 'hop');
      m.until = now + rnd(2500, 5000);
      continue;
    } else if (m.mood !== 'happy') {
      m.frame = 'blink';
      m.until = now + 140;
    } else {
      act(m.c, 'wiggle');
      m.until = now + rnd(2000, 4000);
      continue;
    }
    paint(m.c, m.mood, m.frame);
  }
}

/** 캔버스를 살아 있는 캐릭터로 등록한다. 반환: { poke(), stop() } */
export function live(c: HTMLCanvasElement, mood: Mood) {
  const m: Live = { c, mood, frame: '', seq: null, until: performance.now() + rnd(800, 2500) };
  paint(c, mood, '');
  LIVE.add(m);
  if (!ticker) ticker = window.setInterval(tick, 100);
  return {
    // 톡 건드리면 데굴 흔들리며 잠깐 웃는다
    poke() {
      act(c, 'poke');
      paint(c, 'happy', '');
      m.frame = 'poke';
      m.until = performance.now() + 1100;
    },
    stop() {
      LIVE.delete(m);
      if (!LIVE.size) {
        clearInterval(ticker);
        ticker = 0;
      }
    },
  };
}
