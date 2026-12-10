// 쓰기 패드 판정: 획순 따라 쓰기(trace) / 보고 쓰기(write)
// KanjiVG 획 데이터(109×109 좌표)와 손으로 그린 획을 비교한다.
//  - 두 획을 같은 개수의 점으로 다시 나눈 뒤 평균 거리, 시작점 거리, 길이 비율로 판정
//  - 다음에 써야 할 획과 맞으면 그 획을 붓글씨로 바로잡아 그린다
//  - 다른 획과 맞으면 '순서', 거꾸로면 '방향', 아무것과도 안 맞으면 '모양' 실수
import { strokePaths } from './util';

const N = 24; // 비교용 점 개수
const SIZE = 109; // KanjiVG 좌표 크기
type Pt = [number, number];
export interface Stroke {
  d: string;
  len: number;
  pts: Pt[];
  path2d: Path2D;
}
interface PlacedStroke extends Stroke {
  ox: number;
  oy: number;
  ch: number;
  no: number;
}
export interface PadResult {
  mistakes: number;
  hints: number;
  strokes: number;
}
const cache = new Map<string, Stroke[]>();

/** 한자의 획(각 획: 109 좌표계의 점 배열 + 원래 path d) */
export async function loadStrokes(c: string): Promise<Stroke[]> {
  const hit = cache.get(c);
  if (hit) return hit;
  const ds = await strokePaths(c);
  // getPointAtLength는 문서에 붙은 SVG에서만 확실히 동작한다
  const ns = 'http://www.w3.org/2000/svg';
  const svg = document.createElementNS(ns, 'svg');
  svg.setAttribute('viewBox', `0 0 ${SIZE} ${SIZE}`);
  svg.style.cssText = 'position:absolute;width:0;height:0;overflow:hidden;visibility:hidden';
  document.body.append(svg);
  const strokes = ds.map((d) => {
    const p = document.createElementNS(ns, 'path');
    p.setAttribute('d', d);
    svg.append(p);
    const len = p.getTotalLength();
    const pts: Pt[] = [];
    for (let i = 0; i < 64; i++) {
      const q = p.getPointAtLength((len * i) / 63);
      pts.push([q.x, q.y]);
    }
    return { d, len, pts, path2d: new Path2D(d) };
  });
  svg.remove();
  cache.set(c, strokes);
  return strokes;
}

function pathLen(pts: Pt[]) {
  let L = 0;
  for (let i = 1; i < pts.length; i++) L += Math.hypot(pts[i][0] - pts[i - 1][0], pts[i][1] - pts[i - 1][1]);
  return L;
}

export function resample(pts: Pt[], n = N): Pt[] {
  if (pts.length < 2) return Array.from({ length: n }, () => pts[0] || [0, 0]);
  const step = pathLen(pts) / (n - 1);
  const out = [pts[0]];
  let acc = 0;
  let prev = pts[0];
  for (let i = 1; i < pts.length && out.length < n; i++) {
    const cur = pts[i];
    let d = Math.hypot(cur[0] - prev[0], cur[1] - prev[1]);
    while (acc + d >= step && out.length < n) {
      const t = (step - acc) / d;
      const q: Pt = [prev[0] + (cur[0] - prev[0]) * t, prev[1] + (cur[1] - prev[1]) * t];
      out.push(q);
      prev = q;
      d = Math.hypot(cur[0] - prev[0], cur[1] - prev[1]);
      acc = 0;
    }
    acc += d;
    prev = cur;
  }
  while (out.length < n) out.push(pts[pts.length - 1]);
  return out;
}

const meanDist = (a: Pt[], b: Pt[]) => a.reduce((s, p, i) => s + Math.hypot(p[0] - b[i][0], p[1] - b[i][1]), 0) / a.length;

/** 그린 획 vs 정답 획 → { ok, reversed, score } */
export function compare(drawn: Pt[], stroke: Stroke, loose = false) {
  const A = resample(drawn);
  const B = resample(stroke.pts);
  const dl = pathLen(drawn);
  const short = stroke.len < 14; // 점·짧은 획은 위치만 본다
  const fwd = meanDist(A, B);
  const rev = meanDist(A, [...B].reverse());
  const startD = Math.hypot(A[0][0] - B[0][0], A[0][1] - B[0][1]);
  const ratio = dl / Math.max(stroke.len, 1);
  // 보고 쓰기(loose)는 본보기가 없으니 위치·크기 오차를 더 받아 준다
  const tol = (short ? 16 : 13) * (loose ? 1.4 : 1);
  const lenOk = short ? dl < (loose ? 50 : 40) : ratio > (loose ? 0.35 : 0.45) && ratio < (loose ? 2.8 : 2.2);
  const ok = fwd < tol && startD < (short ? 20 : 24) * (loose ? 1.35 : 1) && lenOk;
  const reversed = !ok && rev < tol && lenOk && !short;
  return { ok, reversed, score: fwd };
}

/** 칸 배치: 한 칸이 너무 작아지지 않게(최소 84px) 필요하면 여러 줄 */
export function layout(n: number, size: number) {
  const cols = Math.max(1, Math.min(n, Math.floor(size / 84) || 1));
  const rows = Math.ceil(n / cols);
  const cell = Math.min(n === 1 ? size : 150, Math.floor(size / cols));
  return { cols, rows, cell, W: cell * cols, H: cell * rows };
}

/**
 * 캔버스 하나에 글자 여러 칸을 나란히 놓고 이어서 쓴다.
 * hooks: say(text, cls) 안내 문구, count(text) 진행 표시, done({ mistakes, hints, strokes }) 마지막 획까지 쓴 뒤
 */
interface PadOpts {
  chars: string[];
  mode: 'trace' | 'write';
  cols: number;
  rows: number;
  cell: number;
  dpr: number;
  say: (text: string, cls: string) => void;
  count: (text: string) => void;
  done?: (r: PadResult) => void;
}

export class Pad {
  canvas: HTMLCanvasElement;
  ctx: CanvasRenderingContext2D;
  chars: string[];
  mode: 'trace' | 'write';
  cols: number;
  rows: number;
  cell: number;
  dpr: number;
  n: number;
  scale: number;
  hooks: Pick<PadOpts, 'say' | 'count' | 'done'>;
  strokes: PlacedStroke[] = [];
  timer = 0;
  done = 0;
  mistakes = 0;
  hints = 0;
  missOnThis = 0;
  drawing: Pt[] | null = null;
  flash: number | null = null;
  finished = false;
  listeners: Record<string, (e: PointerEvent) => void>;

  constructor(canvas: HTMLCanvasElement, { chars, mode, cols, rows, cell, dpr, say, count, done }: PadOpts) {
    this.canvas = canvas;
    this.chars = chars;
    this.mode = mode;
    this.cols = cols;
    this.rows = rows;
    this.cell = cell;
    this.dpr = dpr;
    this.hooks = { say, count, done };
    this.n = chars.length;
    this.ctx = canvas.getContext('2d') as CanvasRenderingContext2D;
    this.scale = (cell * dpr) / SIZE;
    const down = (e: PointerEvent) => {
      if (this.finished || !this.strokes.length) return;
      canvas.setPointerCapture(e.pointerId);
      this.drawing = [this.toUnit(e)];
      e.preventDefault();
    };
    const move = (e: PointerEvent) => {
      if (!this.drawing) return;
      const p = this.toUnit(e);
      const last = this.drawing[this.drawing.length - 1];
      if (Math.hypot(p[0] - last[0], p[1] - last[1]) > 0.6) {
        this.drawing.push(p);
        this.render();
      }
      e.preventDefault();
    };
    const end = (e: PointerEvent) => {
      if (!this.drawing) return;
      const pts = this.drawing;
      this.drawing = null;
      if (e.type !== 'pointercancel') this.judge(pts);
      else this.render();
    };
    this.listeners = { pointerdown: down, pointermove: move, pointerup: end, pointercancel: end };
    for (const [k, f] of Object.entries(this.listeners)) canvas.addEventListener(k, f as EventListener);
  }

  state() {
    this.done = 0;
    this.mistakes = 0;
    this.hints = 0;
    this.missOnThis = 0;
    this.drawing = null;
    this.flash = null;
    this.finished = false;
  }

  destroy() {
    clearTimeout(this.timer);
    for (const [k, f] of Object.entries(this.listeners)) this.canvas.removeEventListener(k, f as EventListener);
  }

  /** 글자마다 획을 불러와 칸 위치만큼 옮겨 이어 붙인다 */
  async load() {
    try {
      const list = await Promise.all(this.chars.map((ch) => loadStrokes(ch)));
      this.strokes = list.flatMap((ss, j) => {
        const ox = (j % this.cols) * SIZE,
          oy = Math.floor(j / this.cols) * SIZE;
        return ss.map((st, no) => ({ ...st, ox, oy, ch: j, no, pts: st.pts.map(([x, y]) => [x + ox, y + oy]) }));
      });
      this.reset();
    } catch {
      this.hooks.say('획순 데이터를 불러오지 못했어요.', 'ng');
    }
  }

  reset() {
    this.state();
    this.hooks.say(
      this.mode === 'trace' ? '빨간 점에서 시작해 흐린 획을 따라 쓰세요' : this.n > 1 ? '칸마다 한 글자씩, 획순대로 이어서 써 보세요' : '획순대로 써 보세요',
      '',
    );
    this.render();
  }

  result() {
    return { mistakes: this.mistakes, hints: this.hints, strokes: this.strokes.length, finished: this.finished };
  }

  toUnit(e: PointerEvent): Pt {
    const r = this.canvas.getBoundingClientRect();
    return [((e.clientX - r.left) / r.width) * SIZE * this.cols, ((e.clientY - r.top) / r.height) * SIZE * this.rows];
  }

  grid() {
    const { ctx, dpr, n, cols } = this;
    const c = this.cell * dpr;
    ctx.save();
    ctx.strokeStyle = '#E5DED2';
    ctx.lineWidth = 1 * dpr;
    for (let j = 0; j < n; j++) {
      const x = (j % cols) * c,
        y = Math.floor(j / cols) * c;
      ctx.setLineDash([4 * dpr, 4 * dpr]);
      ctx.beginPath();
      ctx.moveTo(x + c / 2, y);
      ctx.lineTo(x + c / 2, y + c);
      ctx.moveTo(x, y + c / 2);
      ctx.lineTo(x + c, y + c / 2);
      ctx.stroke();
      if (n > 1) {
        ctx.setLineDash([]);
        ctx.strokeStyle = '#D6CEC0';
        ctx.strokeRect(x + 0.5 * dpr, y + 0.5 * dpr, c - dpr, c - dpr);
        ctx.strokeStyle = '#E5DED2';
      }
    }
    ctx.restore();
  }

  strokePath(i: number, color: string, width: number) {
    const { ctx } = this;
    const st = this.strokes[i];
    ctx.save();
    ctx.scale(this.scale, this.scale);
    ctx.translate(st.ox, st.oy);
    ctx.strokeStyle = color;
    ctx.lineWidth = width;
    ctx.lineCap = 'round';
    ctx.lineJoin = 'round';
    ctx.stroke(st.path2d);
    ctx.restore();
  }

  dot(i: number, color: string, r: number) {
    const { ctx } = this;
    const [x, y] = this.strokes[i].pts[0];
    ctx.save();
    ctx.fillStyle = color;
    ctx.beginPath();
    ctx.arc(x * this.scale, y * this.scale, r * this.dpr, 0, Math.PI * 2);
    ctx.fill();
    ctx.restore();
  }

  render() {
    const { ctx, canvas, strokes, mode, done, flash, drawing } = this;
    ctx.clearRect(0, 0, canvas.width, canvas.height);
    this.grid();
    if (mode === 'trace') for (let i = done; i < strokes.length; i++) this.strokePath(i, '#E4DDD2', 6);
    for (let i = 0; i < done; i++) this.strokePath(i, '#1E2A3A', 5.5);
    if (flash != null && flash < strokes.length) {
      this.strokePath(flash, 'rgba(194,65,45,.75)', 5.5);
      this.dot(flash, '#C2412D', 4.5);
    }
    // 따라 쓰기: 다음 획의 시작점
    if (mode === 'trace' && done < strokes.length && flash == null) this.dot(done, 'rgba(194,65,45,.85)', 4);
    if (drawing && drawing.length > 1) {
      ctx.save();
      ctx.scale(this.scale, this.scale);
      ctx.strokeStyle = '#3B5B8C';
      ctx.lineWidth = 4.5;
      ctx.lineCap = 'round';
      ctx.lineJoin = 'round';
      ctx.beginPath();
      ctx.moveTo(drawing[0][0], drawing[0][1]);
      for (const p of drawing.slice(1)) ctx.lineTo(p[0], p[1]);
      ctx.stroke();
      ctx.restore();
    }
    if (strokes.length) {
      const cur = strokes[Math.min(done, strokes.length - 1)];
      this.hooks.count(this.n > 1 ? `${Math.min(cur.ch + 1, this.n)}번째 글자 · ${done} / ${strokes.length}획` : `${done} / ${strokes.length}획`);
    } else this.hooks.count('');
  }

  hint(auto = false) {
    if (this.finished || this.done >= this.strokes.length) return;
    if (!auto) this.hints++;
    this.flash = this.done;
    this.render();
    clearTimeout(this.timer);
    this.timer = window.setTimeout(() => {
      this.flash = null;
      this.render();
    }, 900);
  }

  finish() {
    this.finished = true;
    const { mistakes, hints } = this;
    if (this.mode === 'trace') this.hooks.say('다 썼어요!', 'ok');
    else
      this.hooks.say(
        mistakes === 0 && hints === 0 ? '완벽해요!' : `다 썼어요 · 실수 ${mistakes}번${hints ? ` · 힌트 ${hints}번` : ''}`,
        mistakes === 0 && hints === 0 ? 'ok' : '',
      );
    this.hooks.done?.({ mistakes, hints, strokes: this.strokes.length });
  }

  judge(pts: Pt[]) {
    const { strokes, mode, n } = this;
    if (pathLen(pts) < 3 && strokes[this.done].len >= 14) return; // 스치기만 한 것은 무시
    const loose = mode === 'write';
    const r = compare(pts, strokes[this.done], loose);
    if (r.ok) {
      const prevCh = strokes[this.done].ch;
      this.done++;
      this.missOnThis = 0;
      const nextCh = strokes[this.done]?.ch;
      this.hooks.say(this.done < strokes.length ? (nextCh !== prevCh ? '좋아요, 다음 글자' : mode === 'trace' ? '좋아요, 다음 획' : '좋아요') : '', '');
      if (this.done >= strokes.length) {
        this.render();
        this.finish();
        return;
      }
    } else if (mode === 'trace') {
      // 따라 쓰기는 연습: 실수로 세지 않고, 써야 할 획을 다시 보여 주기만 한다
      this.hooks.say(
        n > 1 ? `빨간 점에서 시작해 흐린 획을 따라 그어 보세요 (${strokes[this.done].ch + 1}번째 글자)` : '빨간 점에서 시작해 흐린 획을 따라 그어 보세요',
        '',
      );
      this.hint(true);
      return;
    } else {
      this.mistakes++;
      this.missOnThis++;
      // 다른 획과 맞는지 → 순서 실수
      let other = -1;
      for (let j = this.done + 1; j < strokes.length; j++)
        if (compare(pts, strokes[j], loose).ok) {
          other = j;
          break;
        }
      const cur = strokes[this.done];
      if (other >= 0)
        this.hooks.say(strokes[other].ch !== cur.ch ? `아직 ${cur.ch + 1}번째 글자를 쓰는 중이에요` : `순서가 달라요 · 지금은 ${cur.no + 1}번째 획`, 'ng');
      else if (r.reversed) this.hooks.say('방향이 반대예요', 'ng');
      else this.hooks.say('모양이 달라요 · 다시 써 보세요', 'ng');
      this.canvas.classList.remove('shake');
      void this.canvas.offsetWidth;
      this.canvas.classList.add('shake');
      if (this.missOnThis >= 3) this.hint(true); // 세 번 틀리면 저절로 보여 준다
    }
    this.render();
  }
}

/** 퀴즈 채점: 따라 쓰기는 끝까지 쓰면 통과(실수를 세지 않음), 보고 쓰기는 힌트 없이 실수가 획 수의 1/4 이하(최소 1) */
export function writeOk(mode: 'trace' | 'write', r: PadResult) {
  if (mode === 'trace') return true;
  return r.hints === 0 && r.mistakes <= Math.max(1, Math.floor(r.strokes / 4));
}
