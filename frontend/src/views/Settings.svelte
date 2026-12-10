<script lang="ts">
  // 설정: 하루 목표, 후리가나, 발음 자동 재생, 시간대, 닉네임·비밀번호, 로그아웃·탈퇴, 출처
  import { app, me, toast, go } from '../lib/state.svelte';
  import { errMsg } from '../lib/util';
  import type { User, UserRes } from '../lib/types';
  import { api } from '../lib/api';
  import Icon from '../components/Icon.svelte';

  const TZS = [
    'Asia/Seoul',
    'Asia/Tokyo',
    'Asia/Shanghai',
    'Asia/Singapore',
    'Europe/London',
    'Europe/Berlin',
    'America/New_York',
    'America/Los_Angeles',
    'Australia/Sydney',
  ];
  const first = me(); // 로그아웃 직후 화면이 바뀌기 전까지는 처음 값으로 그린다
  const u: User = $derived(app.user ?? first);
  const guest = $derived(u.role === 'guest');
  let nick = $state(first.nickname);
  let cur = $state('');
  let pw = $state('');
  let pw2 = $state('');
  let pwErr = $state('');

  async function patch(body: Partial<User>) {
    try {
      const r = await api<UserRes>('PATCH', '/api/me/settings', body);
      app.user = r.user;
      toast('저장했어요.');
    } catch (e) {
      toast(errMsg(e));
    }
  }
  async function changePw(e: SubmitEvent) {
    e.preventDefault();
    pwErr = '';
    if (pw !== pw2) {
      pwErr = '새 비밀번호가 서로 달라요.';
      return;
    }
    try {
      await api('PATCH', '/api/me/password', { current: cur, password: pw });
      cur = pw = pw2 = '';
      toast('비밀번호를 바꿨어요. 다른 기기에서는 다시 로그인해야 해요.');
    } catch (err) {
      pwErr = errMsg(err);
    }
  }
  async function logout() {
    await api('POST', '/api/auth/logout');
    app.user = null;
    go('#/login');
  }
  async function leave() {
    const msg = guest ? '손님 기록을 모두 지울까요? 되돌릴 수 없어요.' : '탈퇴하면 학습 기록과 시험 기록이 모두 지워지고 되돌릴 수 없어요. 계속할까요?';
    if (!confirm(msg)) return;
    let password = '';
    if (!guest) {
      password = prompt('확인을 위해 비밀번호를 입력해 주세요.') || '';
      if (!password) return;
    }
    try {
      await api('DELETE', '/api/me', { password });
      app.user = null;
      go('#/login');
    } catch (e) {
      toast(errMsg(e));
    }
  }
</script>

{#snippet radio(name: keyof User, value: unknown, options: [unknown, string][])}
  <div class="seg">
    {#each options as [v, label] (String(v))}<button class="opt" type="button" aria-pressed={value === v} onclick={() => patch({ [name]: v })}>
        {label}
      </button>{/each}
  </div>
{/snippet}

<div class="page narrow">
  <div class="row">
    <a class="iconbtn" href="#/records" aria-label="기록으로"><Icon name="back" /></a>
    <h1 style="margin:0;font-size:22px">설정</h1>
  </div>
  {#if guest}
    <a class="card blue" href="#/login" style="text-decoration:none;color:var(--ink);font-size:13px">
      손님으로 학습 중이에요. <b>회원가입</b>하면 지금까지의 기록이 그대로 옮겨져요.
    </a>
  {/if}
  <section class="card col" style="gap:14px">
    <h2>학습</h2>
    <div class="col" style="gap:6px">
      <b class="small">하루 목표 (복습 개수)</b>{@render radio('goal', u.goal, [
        ['light', '가볍게 · 8자'],
        ['normal', '보통 · 12자'],
        ['hard', '열심히 · 20자'],
      ])}
    </div>
    <div class="col" style="gap:6px">
      <b class="small">후리가나</b>{@render radio('furigana', u.furigana, [
        ['all', '모두 표시'],
        ['hide_learned', '배운 한자는 숨김'],
      ])}
    </div>
    <div class="col" style="gap:6px">
      <b class="small">하루 세트 수 (1세트 = 새 한자 5자)</b>{@render radio('dailySets', u.dailySets || 0, [
        [0, '매일 묻기'],
        [1, '1'],
        [2, '2'],
        [3, '3'],
        [4, '4'],
      ])}
    </div>
    <label class="field">
      하루 새 단어 수 (단어 세트, 한자 세트와 따로)
      <select value={u.wordDaily || 5} onchange={(e) => patch({ wordDaily: Number((e.currentTarget as HTMLSelectElement).value) })}>
        {#each Array.from({ length: 20 }, (_, i) => i + 1) as n (n)}<option value={n}>{n}개{n === 5 ? ' (기본)' : ''}</option>{/each}
      </select>
    </label>
    <div class="col" style="gap:6px">
      <b class="small">복습에 쓰기 문제 (따라 쓰기·보고 쓰기)</b>{@render radio('writing', u.writing !== false, [
        [true, '넣기'],
        [false, '빼기'],
      ])}
    </div>
    <div class="col" style="gap:6px">
      <b class="small">음독 표기</b>{@render radio('onKana', u.onKana || 'kata', [
        ['kata', '가타카나 · セイ'],
        ['hira', '히라가나 · せい'],
      ])}
    </div>
    <div class="col" style="gap:6px">
      <b class="small">한자 카드를 열 때 발음 자동 재생</b>{@render radio('autoplay', u.autoplay, [
        [false, '끄기'],
        [true, '켜기'],
      ])}
    </div>
    <label class="field">
      시간대 (하루가 바뀌는 기준)
      <select value={u.tz} onchange={(e) => patch({ tz: (e.currentTarget as HTMLSelectElement).value })}>
        {#each [...new Set([u.tz, ...TZS])] as t (t)}<option value={t}>{t}</option>{/each}
      </select>
    </label>
  </section>

  <section class="card col" style="gap:12px">
    <h2>계정</h2>
    <label class="field">
      닉네임
      <div class="row" style="gap:8px">
        <input bind:value={nick} maxlength="20" autocomplete="nickname" /><button class="btn small" type="button" onclick={() => patch({ nickname: nick })}>
          저장
        </button>
      </div>
    </label>
    {#if !guest}
      <div class="small muted">아이디: {u.login}</div>
      <form class="col" style="gap:10px" onsubmit={changePw}>
        <b class="small">비밀번호 바꾸기</b>
        <label class="field">현재 비밀번호<input type="password" autocomplete="current-password" bind:value={cur} /></label>
        <label class="field">
          새 비밀번호<input type="password" autocomplete="new-password" bind:value={pw} /><span class="hint">8자 이상, 영문과 숫자를 함께</span>
        </label>
        <label class="field">새 비밀번호 확인<input type="password" autocomplete="new-password" bind:value={pw2} /></label>
        {#if pwErr}<div class="err-box">{pwErr}</div>{/if}
        <button class="btn ghost" type="submit">비밀번호 바꾸기</button>
      </form>
    {/if}
    <div class="row" style="gap:8px;flex-wrap:wrap">
      {#if !guest}<button class="btn ghost" type="button" onclick={logout}>로그아웃</button>{/if}
      {#if u.role !== 'admin'}<button class="btn ghost" type="button" onclick={leave} style="color:var(--sakura)">
          {guest ? '손님 기록 지우기' : '회원 탈퇴'}
        </button>{/if}
      {#if u.role === 'admin'}<a class="btn ghost" href="#/admin">관리자 화면</a>{/if}
    </div>
  </section>

  <section class="card col" style="font-size:12px;color:var(--muted);line-height:1.6;gap:4px">
    <h2 style="color:var(--ink)">데이터 출처</h2>
    <span>
      한자 읽기·획수: <a href="https://www.edrdg.org/wiki/index.php/KANJIDIC_Project" target="_blank" rel="noopener">KANJIDIC2</a> (EDRDG, CC BY-SA 4.0)
    </span>
    <span>획순: <a href="https://kanjivg.tagaini.net" target="_blank" rel="noopener">KanjiVG</a> (Ulrich Apel, CC BY-SA 3.0)</span>
    <span>
      JLPT 단어 목록: <a href="https://github.com/jamsinclair/open-anki-jlpt-decks" target="_blank" rel="noopener">open-anki-jlpt-decks</a> (MIT,
      <a href="https://www.tanos.co.uk/jlpt/" target="_blank" rel="noopener">tanos.co.uk</a>
      목록 기반) · 단어 읽기: <a href="https://www.edrdg.org/wiki/index.php/JMdict-EDICT_Dictionary_Project" target="_blank" rel="noopener">JMdict</a> (EDRDG, CC
      BY-SA 4.0)
    </span>
    <span>한국어 훈음·대표 단어·단어 뜻·예문과 번역은 이 서비스에서 직접 작성했습니다.</span>
    <a href="#/terms">이용약관</a>
  </section>
</div>
