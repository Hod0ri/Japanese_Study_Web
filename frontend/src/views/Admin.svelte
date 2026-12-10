<script lang="ts">
  // 관리자: 회원 관리(검색·필터·잠금 해제·비밀번호 초기화), 콘텐츠 다시 읽기
  import { me, toast } from '../lib/state.svelte';
  import { api } from '../lib/api';
  import { gradeName, errMsg } from '../lib/util';
  import type { AdminStats, AdminUser, AdminUsers, ContentReport } from '../lib/types';
  import Icon from '../components/Icon.svelte';

  type Filter = 'all' | 'locked' | 'must_change';
  const STATUS: Record<AdminUser['status'], [string, string]> = {
    ok: ['정상', 'green'],
    locked: ['잠김', 'pink'],
    must_change: ['비밀번호 변경 대기', 'blue'],
  };
  const FILTERS: [Filter, string][] = [
    ['all', '전체'],
    ['locked', '잠김'],
    ['must_change', '비밀번호 변경 대기'],
  ];
  const isAdmin = me().role === 'admin';
  let stats = $state<AdminStats | null>(null);
  let list = $state<AdminUsers | null>(null);
  let report = $state<ContentReport | null>(null);
  let reportMsg = $state('');
  let q = $state('');
  let filter = $state<Filter>('all');
  let page = $state(1);
  let modal = $state<{ u: AdminUser; temp: string } | null>(null);
  let err = $state('');

  async function load() {
    try {
      list = await api<AdminUsers>('GET', `/api/admin/users?q=${encodeURIComponent(q)}&filter=${filter}&page=${page}`);
    } catch (e) {
      err = errMsg(e);
    }
  }
  if (isAdmin) {
    Promise.all([api<AdminStats>('GET', '/api/admin/stats'), api<ContentReport>('GET', '/api/admin/content')])
      .then(([s, r]) => {
        stats = s;
        report = r;
      })
      .catch((e) => (err = errMsg(e)));
    load();
  }
  let t = 0;
  function onSearch() {
    clearTimeout(t);
    t = window.setTimeout(() => {
      page = 1;
      load();
    }, 300);
  }
  function setFilter(v: Filter) {
    filter = v;
    page = 1;
    load();
  }
  async function unlock(u: AdminUser) {
    await api('POST', `/api/admin/users/${u.id}/unlock`);
    toast('잠금을 풀었어요.');
    load();
  }
  async function reset() {
    if (!modal) return;
    const r = await api<{ login: string; tempPassword: string }>('POST', `/api/admin/users/${modal.u.id}/reset-password`);
    modal = { ...modal, temp: r.tempPassword };
  }
  async function copy() {
    if (!modal) return;
    try {
      await navigator.clipboard.writeText(modal.temp);
      toast('복사했어요.');
    } catch {
      toast('직접 선택해서 복사해 주세요.');
    }
  }
  function close() {
    const had = modal?.temp;
    modal = null;
    if (had) load();
  }
  async function reload() {
    try {
      report = await api<ContentReport>('POST', '/api/admin/content/reload');
      reportMsg = '다시 읽었어요.';
    } catch (e) {
      reportMsg = errMsg(e);
    }
  }
  const errs = $derived(report ? report.files.flatMap((f) => f.errors.map((e) => `${f.file}:${e.line} ${e.c || ''} ${e.msg}`)) : []);
  const patches = $derived(report ? report.files.filter((f) => f.source === 'patch') : []);
</script>

{#if !isAdmin}
  <div class="center-msg">관리자만 볼 수 있어요.</div>
{:else if err}
  <div class="center-msg">{err}</div>
{:else if !stats || !list}
  <div class="center-msg">불러오는 중…</div>
{:else}
  <div class="page">
    <div class="page-title">
      <h1>회원 관리</h1>
      <span class="jp" lang="ja">管理者</span>
    </div>
    <div style="display:grid;grid-template-columns:repeat(auto-fit,minmax(160px,1fr));gap:12px">
      {#each [['전체 회원', stats.members], ['오늘 세트 완료', stats.doneToday], ['손님', stats.guests], ['로그인 잠김', stats.locked], ['비밀번호 변경 대기', stats.mustChange]] as [l, v] (l)}
        <div class="card">
          <div class="small muted">{l}</div>
          <div style="font-size:24px;font-weight:700">{v}명</div>
        </div>
      {/each}
    </div>

    <section class="card fan col" style="gap:14px;padding:20px">
      <div class="row" style="flex-wrap:wrap;gap:10px">
        <label style="flex:1;min-width:240px;position:relative;display:flex;align-items:center">
          <span style="position:absolute;left:10px;color:var(--muted)"><Icon name="search" /></span>
          <input
            type="search"
            placeholder="아이디 또는 닉네임 검색"
            aria-label="아이디 또는 닉네임 검색"
            bind:value={q}
            oninput={onSearch}
            style="width:100%;height:44px;padding:0 12px 0 38px;border:1px solid var(--line2);border-radius:10px;background:#fff"
          />
        </label>
        <div class="row" role="group" aria-label="상태 필터" style="gap:6px">
          {#each FILTERS as [v, label] (v)}
            <button class="opt" type="button" aria-pressed={filter === v} onclick={() => setFilter(v)}>{label}</button>
          {/each}
        </div>
      </div>
      <div class="scroll-x">
        <table class="simple" style="min-width:720px">
          <thead>
            <tr>
              {#each ['아이디', '닉네임', '가입일', '마지막 학습', '상태', ''] as h, i (i)}<th>{h}</th>{/each}
            </tr>
          </thead>
          <tbody>
            {#each list.users as u (u.id)}
              <tr>
                <td style="font-weight:500">
                  {u.login}{#if u.role === 'admin'}<span class="chip blue" style="margin-left:6px">관리자</span>{/if}
                </td>
                <td>{u.nickname}</td><td class="muted">{u.joined}</td><td class="muted">{u.lastStudy || '-'}</td>
                <td><span class="chip {STATUS[u.status][1]}">{STATUS[u.status][0]}</span></td>
                <td style="text-align:right;white-space:nowrap">
                  {#if u.status === 'locked'}<button class="btn ghost small" type="button" style="margin-right:6px" onclick={() => unlock(u)}>
                      잠금 해제
                    </button>{/if}
                  <button class="btn ghost small" type="button" onclick={() => (modal = { u, temp: '' })}>비밀번호 초기화</button>
                </td>
              </tr>
            {:else}
              <tr><td colspan="6" style="text-align:center;color:var(--muted)">회원이 없어요.</td></tr>
            {/each}
          </tbody>
        </table>
      </div>
      <div class="between small muted">
        <span>{list.total ? (list.page - 1) * list.size + 1 : 0}–{Math.min(list.page * list.size, list.total)} / {list.total}명</span>
        <div class="row" style="gap:6px">
          <button
            class="btn ghost small"
            type="button"
            disabled={list.page <= 1}
            onclick={() => {
              page--;
              load();
            }}
          >
            이전
          </button>
          <button
            class="btn ghost small"
            type="button"
            disabled={list.page * list.size >= list.total}
            onclick={() => {
              page++;
              load();
            }}
          >
            다음
          </button>
        </div>
      </div>
    </section>

    {#if report}
      <section class="card col" style="gap:8px">
        <div class="between">
          <b>콘텐츠 {report.ready} / {report.total}자</b><button class="btn ghost small" type="button" onclick={reload}>패치 다시 읽기</button>
        </div>
        <div class="small muted">{report.grades.map((g) => `${gradeName(g.grade)} ${g.ready}/${g.total}`).join(' · ')}</div>
        <div class="small muted">{patches.length ? `패치 파일: ${patches.map((f) => `${f.file}(${f.applied}자)`).join(', ')}` : '패치 파일 없음'}</div>
        {#if reportMsg}<div class="small">{reportMsg}</div>{/if}
        {#if errs.length}<details>
            <summary class="small">건너뛴 줄 {errs.length}개</summary>
            <pre class="small" style="white-space:pre-wrap;margin:0">{errs.join('\n')}</pre>
          </details>{/if}
      </section>
    {/if}
  </div>

  {#if modal}
    <!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_static_element_interactions -->
    <div
      class="modal-bg"
      onclick={(e) => {
        if (e.target === e.currentTarget) close();
      }}
    >
      <div class="modal" role="dialog" aria-modal="true" aria-label="비밀번호 초기화">
        <h2>비밀번호 초기화</h2>
        <div class="col" style="gap:14px">
          {#if !modal.temp}
            <p style="margin:0;font-size:14px;line-height:1.6">
              <b>{modal.u.login}</b> ({modal.u.nickname}) 님의 비밀번호를 초기화할까요? 지금 비밀번호로는 더 이상 로그인할 수 없어요.
            </p>
            <div class="row" style="justify-content:flex-end;gap:8px">
              <button class="btn ghost" type="button" onclick={close}>취소</button>
              <button class="btn danger" type="button" onclick={reset}>초기화</button>
            </div>
          {:else}
            <p style="margin:0;font-size:14px"><b>{modal.u.login}</b> 님의 임시 비밀번호예요. 사용자에게 전달해 주세요.</p>
            <div class="row" style="padding:14px 16px;border-radius:12px;background:var(--indigo-soft)">
              <span class="mono" style="flex:1;font-size:22px;font-weight:600;letter-spacing:2px;color:var(--indigo)">{modal.temp}</span>
              <button class="btn ghost small" type="button" onclick={copy}>복사</button>
            </div>
            <p class="small muted" style="margin:0;line-height:1.6">
              이 창을 닫으면 다시 볼 수 없어요. 사용자는 이 비밀번호로 로그인한 뒤 바로 새 비밀번호를 정해야 해요.
            </p>
            <div class="row" style="justify-content:flex-end"><button class="btn" type="button" onclick={close}>확인</button></div>
          {/if}
        </div>
      </div>
    </div>
  {/if}
{/if}
