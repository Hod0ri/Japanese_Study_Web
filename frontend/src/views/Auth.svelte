<script lang="ts">
  // 로그인 / 회원가입(닉네임·아이디·비밀번호만) / 손님으로 시작
  import { app, go } from '../lib/state.svelte';
  import { api } from '../lib/api';
  import { errMsg } from '../lib/util';
  import type { UserRes } from '../lib/types';
  import Mascot from '../components/Mascot.svelte';
  import Footer from '../components/Footer.svelte';

  const wasGuest = app.user?.role === 'guest';
  if (app.user && !wasGuest) go('#/');
  type Mode = 'login' | 'signup';
  let mode = $state<Mode>(wasGuest ? 'signup' : 'login');
  let id = $state('');
  let nick = $state('');
  let pw = $state('');
  let pw2 = $state('');
  let err = $state('');
  let busy = $state(false);
  let idHint = $state({ cls: '', text: '영문 소문자·숫자·밑줄 4~20자' });
  let t = 0;

  function setMode(m: Mode) {
    mode = m;
    err = '';
    busy = false;
  }
  function onId() {
    clearTimeout(t);
    id = id.toLowerCase();
    t = window.setTimeout(async () => {
      if (!id) return;
      const r = await api<{ ok: boolean; reason: string }>('GET', `/api/auth/check-id?login=${encodeURIComponent(id)}`);
      idHint = { cls: r.ok ? 'ok' : 'err', text: r.ok ? '사용할 수 있는 아이디예요' : r.reason };
    }, 350);
  }
  async function login(e: SubmitEvent) {
    e.preventDefault();
    busy = true;
    err = '';
    try {
      const r = await api<UserRes>('POST', '/api/auth/login', { login: id, password: pw });
      app.user = r.user;
      go(r.user?.mustChange ? '#/first-password' : '#/');
    } catch (ex) {
      err = errMsg(ex);
      busy = false;
    }
  }
  async function signup(e: SubmitEvent) {
    e.preventDefault();
    err = '';
    if (pw !== pw2) {
      err = '비밀번호가 서로 달라요.';
      return;
    }
    busy = true;
    try {
      const r = await api<UserRes>('POST', '/api/auth/signup', { login: id, nickname: nick, password: pw });
      app.user = r.user;
      go('#/');
    } catch (ex) {
      err = errMsg(ex);
      busy = false;
    }
  }
  async function guest() {
    const r = await api<UserRes>('POST', '/api/auth/guest');
    app.user = r.user;
    go('#/');
  }
  const tabStyle = (on: boolean) =>
    `height:44px;border:none;background:transparent;font-weight:700;font-size:15px;color:${on ? 'var(--indigo)' : 'var(--faint)'};border-bottom:2px solid ${on ? 'var(--indigo)' : 'transparent'};margin-bottom:-1px`;
</script>

<div style="min-height:100dvh;display:flex;flex-direction:column">
  <header class="wave" style="height:200px;display:flex;flex-direction:column;align-items:center;justify-content:center;gap:10px">
    <div class="row" style="gap:14px">
      <span class="logo" lang="ja" style="width:60px;height:60px;font-size:36px;border-radius:14px">漢</span><Mascot mood="normal" size={56} />
    </div>
    <h1 style="margin:0;font-size:18px">상용한자 한 세트</h1>
    <span lang="ja" style="font-family:var(--mincho);font-size:13px;letter-spacing:4px;opacity:.85">一日一組 · 常用漢字</span>
  </header>
  <main style="width:100%;max-width:440px;margin:-24px auto 0;padding:0 16px 24px;display:flex;flex-direction:column;gap:14px">
    <section class="card fan shadow col" style="padding:18px;gap:14px">
      <div role="tablist" style="display:grid;grid-template-columns:1fr 1fr;border-bottom:1px solid var(--line)">
        <button type="button" role="tab" aria-selected={mode === 'login'} style={tabStyle(mode === 'login')} onclick={() => setMode('login')}>로그인</button>
        <button type="button" role="tab" aria-selected={mode === 'signup'} style={tabStyle(mode === 'signup')} onclick={() => setMode('signup')}>
          회원가입
        </button>
      </div>
      {#if mode === 'login'}
        <form class="col" style="gap:12px" onsubmit={login}>
          <label class="field">아이디<input autocomplete="username" autocapitalize="none" spellcheck="false" required bind:value={id} /></label>
          <label class="field">비밀번호<input type="password" autocomplete="current-password" required bind:value={pw} /></label>
          {#if err}<div class="err-box">{err}</div>{/if}
          <button class="btn block" type="submit" disabled={busy}>로그인</button>
          <p class="small muted" style="margin:0;text-align:center">비밀번호를 잊었다면 관리자에게 문의해 주세요.</p>
        </form>
      {:else}
        <form class="col" style="gap:10px" onsubmit={signup}>
          {#if wasGuest}<div class="card blue" style="font-size:12px">손님으로 학습한 기록이 새 계정으로 그대로 옮겨져요.</div>{/if}
          <label class="field">
            아이디<input autocomplete="username" autocapitalize="none" spellcheck="false" required maxlength="20" bind:value={id} oninput={onId} /><span
              class="hint {idHint.cls}"
            >
              {idHint.text}
            </span>
          </label>
          <label class="field">닉네임<input autocomplete="nickname" required maxlength="20" bind:value={nick} /></label>
          <label class="field">
            비밀번호<input type="password" autocomplete="new-password" required bind:value={pw} /><span class="hint">
              8자 이상, 영문과 숫자를 함께 써 주세요
            </span>
          </label>
          <label class="field">비밀번호 확인<input type="password" autocomplete="new-password" required bind:value={pw2} /></label>
          <p class="note" style="margin:2px 0 0">비밀번호를 잊으면 관리자에게 초기화를 요청해야 해요. 꼭 기억해 두세요.</p>
          {#if err}<div class="err-box">{err}</div>{/if}
          <p class="small muted" style="margin:0;text-align:center">가입하면 <a href="#/terms">이용약관</a>에 동의한 것으로 봐요.</p>
          <button class="btn block" type="submit" disabled={busy}>가입하고 시작하기</button>
        </form>
      {/if}
    </section>
    {#if mode === 'login' && !wasGuest}
      <button class="btn ghost block" type="button" onclick={guest}>로그인 없이 시작하기</button>
    {:else if wasGuest}
      <a class="btn ghost block" href="#/">손님으로 계속하기</a>
    {/if}
    <Footer />
  </main>
</div>
