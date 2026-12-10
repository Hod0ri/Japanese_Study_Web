<script lang="ts">
  // 이용약관 (로그인하지 않아도 볼 수 있다)
  import { app } from '../lib/state.svelte';
  import Icon from '../components/Icon.svelte';
  import Footer from '../components/Footer.svelte';
  const back = app.user ? '#/settings' : '#/login';
</script>

<div class="page narrow terms">
  <div class="row">
    <a class="iconbtn" href={back} aria-label="뒤로"><Icon name="back" /></a>
    <h1 style="margin:0;font-size:22px">이용약관</h1>
  </div>
  <p class="small muted">시행일: 2026년 12월 10일</p>

  <section class="card col">
    <h2>제1조 (목적)</h2>
    <p>이 약관은 hod0ri가 운영하는 「상용한자 한 세트」(https://kanji.hod0ri.me, 이하 '서비스')를 이용하는 데 필요한 기본 사항을 정합니다.</p>
  </section>

  <section class="card col">
    <h2>제2조 (서비스 내용)</h2>
    <p>
      서비스는 한국어 사용자가 일본 상용한자와 JLPT 단어를 학습하도록 돕는 무료 학습 사이트입니다. 오늘의 세트, 단어 세트, 주간·모의 시험, 학습 기록 등을
      제공합니다.
    </p>
    <p>
      서비스는 개인이 운영하며, 내용과 기능은 더 나은 학습을 위해 예고 없이 바뀌거나 일시적으로 중단될 수 있습니다. 서비스를 끝내야 할 때는 가능한 한 미리
      사이트에 알립니다.
    </p>
  </section>

  <section class="card col">
    <h2>제3조 (계정과 수집하는 정보)</h2>
    <ul>
      <li>회원가입 때 받는 정보는 <b>아이디, 닉네임, 비밀번호</b>뿐입니다. 이메일·전화번호 등 다른 개인정보는 받지 않습니다.</li>
      <li>비밀번호는 원문을 저장하지 않고, 되돌릴 수 없는 방식(scrypt)으로 바꿔 저장합니다.</li>
      <li>학습 기록(푼 문제, 정답 여부, 단계, 시험 결과, 설정)은 학습 기능을 제공하기 위해서만 저장합니다.</li>
      <li>로그인 유지를 위해 세션 쿠키 하나만 씁니다. 광고·추적용 쿠키나 외부 분석 도구는 쓰지 않습니다.</li>
      <li>로그인 없이 시작한 손님 기록은 30일 동안 접속하지 않으면 자동으로 지워집니다.</li>
      <li>수집한 정보는 다른 곳에 제공하거나 판매하지 않습니다.</li>
    </ul>
  </section>

  <section class="card col">
    <h2>제4조 (회원의 의무)</h2>
    <ul>
      <li>다른 사람의 계정을 쓰거나, 자신의 계정을 다른 사람에게 넘기지 않습니다.</li>
      <li>비밀번호는 스스로 관리합니다. 잊은 경우 관리자에게 초기화를 요청할 수 있습니다.</li>
      <li>서비스를 방해하는 행위(비정상적인 대량 요청, 취약점 악용, 다른 사람의 학습 기록에 접근하려는 시도 등)를 하지 않습니다.</li>
      <li>위 사항을 어기면 계정 이용이 제한되거나 삭제될 수 있습니다.</li>
    </ul>
  </section>

  <section class="card col">
    <h2>제5조 (탈퇴와 기록 삭제)</h2>
    <p>
      회원은 설정 화면에서 언제든 탈퇴할 수 있습니다. 탈퇴하면 계정과 학습 기록이 바로 지워지며 되돌릴 수 없습니다. 다만 서비스 운영을 위한 백업 파일에는 탈퇴
      전 기록이 일정 기간 남아 있다가 새 백업으로 바뀌면서 지워집니다.
    </p>
  </section>

  <section class="card col">
    <h2>제6조 (콘텐츠와 저작권)</h2>
    <ul>
      <li>
        서비스의 한국어 훈음, 단어 뜻, 예문과 번역, 화면 구성은 운영자가 직접 작성한 것으로, 허락 없이 복제·배포할 수 없습니다. 개인 학습을 위한 이용은
        자유롭습니다.
      </li>
      <li>
        한자 읽기·획수(KANJIDIC2, JMdict)와 획순(KanjiVG) 데이터는 각 출처의 라이선스(CC BY-SA)를, JLPT 단어 목록은 MIT 라이선스를 따릅니다. 자세한 출처는 설정
        화면의 '데이터 출처'에 있습니다.
      </li>
    </ul>
  </section>

  <section class="card col">
    <h2>제7조 (책임의 한계)</h2>
    <p>
      운영자는 학습 내용이 정확하도록 노력하지만, 모든 내용의 정확성이나 특정 시험의 합격을 보장하지 않습니다. 천재지변, 서버 장애 등 운영자가 막을 수 없는
      사유로 생긴 기록 손실이나 서비스 중단에 대해서는 책임을 지지 않습니다. 단, 운영자의 고의나 중대한 과실로 생긴 손해는 예외로 합니다.
    </p>
  </section>

  <section class="card col">
    <h2>제8조 (약관의 변경)</h2>
    <p>
      약관을 바꿀 때는 바뀐 내용과 시행일을 이 페이지에 7일 전부터 알립니다. 바뀐 약관에 동의하지 않으면 탈퇴할 수 있고, 시행일 뒤에도 계속 이용하면 동의한
      것으로 봅니다.
    </p>
  </section>

  <section class="card col">
    <h2>제9조 (문의)</h2>
    <p>서비스 이용, 비밀번호 초기화, 기록 삭제 요청 등은 아래로 문의해 주세요.</p>
    <p>운영자: hod0ri · 이메일: <a href="mailto:minthod0ri@gmail.com">minthod0ri@gmail.com</a></p>
  </section>

  <Footer />
</div>
