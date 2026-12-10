<script lang="ts">
  // 임시 비밀번호로 로그인한 뒤 새 비밀번호 정하기
  import { app, go } from '../lib/state.svelte';
  import { api } from '../lib/api';
  import type { UserRes } from '../lib/types';
  import Say from '../components/Say.svelte';
  if (!app.user) go('#/login');
  else if (!app.user.mustChange) go('#/');
  let pw = $state('');
  let pw2 = $state('');
  let err = $state('');
  async function save(e: SubmitEvent) {
    e.preventDefault();
    err = '';
    if (pw !== pw2) {
      err = '비밀번호가 서로 달라요.';
      return;
    }
    try {
      const r = await api<UserRes>('POST', '/api/auth/first-password', { password: pw });
      app.user = r.user;
      go('#/');
    } catch (ex) {
      err = (ex as Error).message;
    }
  }
</script>

<div style="max-width:440px;margin:0 auto;padding:40px 16px;display:flex;flex-direction:column;gap:16px">
  <Say text="임시 비밀번호로 로그인했어요. 앞으로 쓸 새 비밀번호를 정해 주세요." />
  <form class="card fan col" style="gap:12px;padding:18px" onsubmit={save}>
    <h1 style="margin:0;font-size:18px">새 비밀번호 설정</h1>
    <label class="field">
      새 비밀번호<input type="password" autocomplete="new-password" required bind:value={pw} /><span class="hint">8자 이상, 영문과 숫자를 함께</span>
    </label>
    <label class="field">새 비밀번호 확인<input type="password" autocomplete="new-password" required bind:value={pw2} /></label>
    {#if err}<div class="err-box">{err}</div>{/if}
    <button class="btn block" type="submit">저장하고 시작하기</button>
  </form>
</div>
