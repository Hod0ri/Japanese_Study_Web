<script lang="ts">
  // 앱 껍데기: 해시 라우터, 로그인 확인, 메뉴, 알림
  import { app } from './lib/state.svelte';
  import { api, loadContent } from './lib/api';
  import type { UserRes } from './lib/types';
  import Nav from './components/Nav.svelte';
  import Home from './views/Home.svelte';
  import SetFlow from './views/SetFlow.svelte';
  import ExtraLesson from './views/ExtraLesson.svelte';
  import ExtraReview from './views/ExtraReview.svelte';
  import WordSet from './views/WordSet.svelte';
  import Words from './views/Words.svelte';
  import Word from './views/Word.svelte';
  import Path from './views/Path.svelte';
  import Grade from './views/Grade.svelte';
  import KanjiDetail from './views/KanjiDetail.svelte';
  import Theme from './views/Theme.svelte';
  import ExamHub from './views/ExamHub.svelte';
  import Exam from './views/Exam.svelte';
  import Records from './views/Records.svelte';
  import Settings from './views/Settings.svelte';
  import Auth from './views/Auth.svelte';
  import FirstPassword from './views/FirstPassword.svelte';
  import Admin from './views/Admin.svelte';
  import Terms from './views/Terms.svelte';
  import Footer from './components/Footer.svelte';

  import type { Component } from 'svelte';
  // [패턴, 화면, 탭, 레이아웃(nav|full), 고정 인자]
  // 화면마다 props 가 달라서(id, kind …) 라우트 표에서는 props 타입을 묶지 않는다
  // eslint-disable-next-line @typescript-eslint/no-explicit-any
  type Route = [RegExp, Component<any>, string | null, 'nav' | 'full', Record<string, string>?];
  const ROUTES: Route[] = [
    [/^\/$/, Home, 'home', 'nav'],
    [/^\/set$/, SetFlow, null, 'full'],
    [/^\/extra\/lesson$/, ExtraLesson, null, 'full'],
    [/^\/extra\/review$/, ExtraReview, null, 'full', { kind: 'review' }],
    [/^\/extra\/write$/, ExtraReview, null, 'full', { kind: 'write' }],
    [/^\/wset$/, WordSet, null, 'full'],
    [/^\/words$/, Words, 'path', 'nav'],
    [/^\/words\/(\d)$/, Words, 'path', 'nav'],
    [/^\/word\/(\d+)$/, Word, 'path', 'nav'],
    [/^\/path$/, Path, 'path', 'nav'],
    [/^\/path\/(\d)$/, Grade, 'path', 'nav'],
    [/^\/kanji\/(\d+)$/, KanjiDetail, 'path', 'nav'],
    [/^\/theme\/(\d+)$/, Theme, 'path', 'nav'],
    [/^\/exam$/, ExamHub, 'exam', 'nav'],
    [/^\/exam\/(\d+)$/, Exam, null, 'full'],
    [/^\/records$/, Records, 'records', 'nav'],
    [/^\/settings$/, Settings, 'records', 'nav'],
    [/^\/admin$/, Admin, 'admin', 'nav'],
    [/^\/login$/, Auth, null, 'full'],
    [/^\/first-password$/, FirstPassword, null, 'full'],
    [/^\/terms$/, Terms, null, 'full'],
  ];

  const hashPath = () => (location.hash || '#/').slice(1) || '/';
  let path = $state(hashPath());
  let nonce = $state(0); // 같은 주소로 다시 가면 화면을 새로 만든다
  let ready = $state(false);
  let failed = $state(false);

  // 로그인 안 했으면 로그인 화면, 임시 비밀번호면 새 비밀번호 화면으로
  const redirect = $derived(
    !ready
      ? null
      : !app.user && path !== '/login' && path !== '/terms'
        ? '#/login'
        : app.user?.mustChange && path !== '/first-password'
          ? '#/first-password'
          : null,
  );
  const route = $derived(ROUTES.find(([re]) => re.test(path)) || ROUTES[0]);
  const View = $derived(route[1]);
  const params = $derived(path.match(route[0])?.slice(1) || []);
  const props = $derived({ ...(route[4] || {}), ...(params.length ? { id: params[0] } : {}) });

  $effect(() => {
    if (redirect) location.hash = redirect;
  });

  $effect(() => {
    const on = () => {
      path = hashPath();
      nonce++;
      window.scrollTo(0, 0);
    };
    window.addEventListener('hashchange', on);
    return () => window.removeEventListener('hashchange', on);
  });

  // 화면 제목: 페이지의 h1 을 따라간다
  let root: HTMLDivElement;
  $effect(() => {
    const set = () => {
      const h1 = root?.querySelector('h1');
      document.title = (h1 ? h1.textContent + ' · ' : '') + '상용한자 한 세트';
    };
    const mo = new MutationObserver(set);
    mo.observe(root, { childList: true, subtree: true });
    set();
    return () => mo.disconnect();
  });

  Promise.all([api<UserRes>('GET', '/api/me'), loadContent()])
    .then(([me]) => {
      app.user = me.user;
      ready = true;
    })
    .catch(() => (failed = true));
</script>

<div bind:this={root} style="display:contents">
  {#if failed}
    <div class="center-msg">서버에 연결하지 못했어요. 잠시 뒤에 새로고침해 주세요.</div>
  {:else if !ready || redirect}
    <div class="center-msg">불러오는 중…</div>
  {:else}
    {#key `${path}#${nonce}`}
      {#if route[3] === 'nav'}
        <div class="shell">
          <Nav tab={route[2]} />
          <main class="main"><View {...props} /><Footer /></main>
        </div>
      {:else}
        <View {...props} />
      {/if}
    {/key}
  {/if}
</div>
<div id="toast" class:on={app.toastOn} role="status">{app.toast}</div>
