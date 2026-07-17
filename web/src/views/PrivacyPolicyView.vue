<template>
  <div class="privacy-page">
    <h1 class="animate-fade-up">Политика и медицинский дисклеймер</h1>
    <p class="updated animate-fade-up delay-1">Обновлено: 17.07.2026</p>

    <!-- Медицинский дисклеймер — самое важное, вынесено в заметный блок -->
    <div class="disclaimer animate-fade-up delay-1">
      ⚠️ <strong>Важно.</strong> Это приложение — не медицинская услуга. Тренировки, курсы ЛФК,
      рекомендации по питанию и любые материалы носят информационный характер и
      <strong>не заменяют консультацию врача</strong>. Мы не ставим диагнозы и не назначаем лечение.
    </div>

    <section class="animate-fade-up delay-2">
      <h2>1. Медицинский дисклеймер</h2>
      <p>
        Андрей — тренер, а не лечащий врач. Все советы в боте и приложении — это общие
        рекомендации по физической активности и здоровому образу жизни, а не индивидуальное
        медицинское заключение.
      </p>
      <ul>
        <li>Перед началом занятий проконсультируйтесь с врачом, особенно если у вас есть
          заболевания, травмы, боли, беременность или хронические состояния.</li>
        <li>При острой боли, ухудшении самочувствия, головокружении или других тревожных
          симптомах немедленно прекратите занятие и обратитесь к специалисту.</li>
        <li>Вы занимаетесь по программам на свой страх и риск и самостоятельно оцениваете
          свои возможности. Мы не несём ответственности за последствия, вызванные
          неправильным или чрезмерным выполнением упражнений.</li>
      </ul>
    </section>

    <section class="animate-fade-up delay-2">
      <h2>2. Какие данные мы собираем</h2>
      <ul>
        <li><strong>Профиль Telegram:</strong> идентификатор, имя, username, фото (через Telegram).</li>
        <li><strong>Данные анкеты:</strong> возраст, рост, вес, пол, уровень подготовки, цели,
          наличие и локализация боли, диагнозы, расписание и доступное оборудование.</li>
        <li><strong>Активность:</strong> прогресс по тренировкам и курсам, дневник питания, отзывы.</li>
        <li><strong>Оплаты:</strong> статус доступа. Платежи проводит Robokassa; мы не храним
          данные банковских карт.</li>
      </ul>
    </section>

    <section class="animate-fade-up delay-3">
      <h2>3. Как мы используем данные</h2>
      <ul>
        <li>Чтобы подбирать программы тренировок и ЛФК под ваши цели и состояние.</li>
        <li>Чтобы показывать прогресс, напоминания и персональные рекомендации.</li>
        <li>Чтобы предоставлять и оплачивать доступ к платным материалам.</li>
        <li>Чтобы улучшать приложение. Мы <strong>не продаём</strong> ваши данные третьим лицам.</li>
      </ul>
    </section>

    <section class="animate-fade-up delay-3">
      <h2>4. Хранение и передача</h2>
      <p>
        Данные хранятся на защищённом сервере и используются только для работы сервиса.
        Мы передаём данные внешним сервисам лишь в объёме, необходимом для их работы:
        Telegram (авторизация и доставка сообщений) и Robokassa (проведение платежей).
      </p>
    </section>

    <section class="animate-fade-up delay-3">
      <h2>5. Ваши права и контакты</h2>
      <p>
        Вы можете запросить изменение или удаление своих данных. По любым вопросам о
        конфиденциальности или удалении аккаунта напишите нам в Telegram-боте.
      </p>
    </section>

    <button class="btn btn-secondary back-btn animate-fade-up delay-4" @click="goBack">
      Назад
    </button>
  </div>
</template>

<script setup lang="ts">
import { useRouter } from 'vue-router'

const router = useRouter()

function goBack() {
  if (window.history.length > 1) router.back()
  else router.replace('/')
}
</script>

<style scoped>
.privacy-page {
  padding: 16px;
  max-width: 640px;
  margin: 0 auto;
  color: var(--text-color);
}

h1 {
  font-size: 22px;
  margin-bottom: 4px;
}

.updated {
  color: var(--hint-color);
  font-size: 13px;
  margin-bottom: 16px;
}

.disclaimer {
  padding: 14px;
  border-radius: 10px;
  background: color-mix(in srgb, #ff3b30 10%, transparent);
  color: #ff3b30;
  font-size: 14px;
  line-height: 1.5;
  margin-bottom: 20px;
}

section {
  margin-bottom: 20px;
}

h2 {
  font-size: 16px;
  margin-bottom: 8px;
}

p {
  font-size: 14px;
  line-height: 1.55;
  color: var(--hint-color);
  margin: 0 0 8px;
}

ul {
  margin: 0;
  padding-left: 20px;
}

li {
  font-size: 14px;
  line-height: 1.55;
  color: var(--hint-color);
  margin-bottom: 6px;
}

strong {
  color: var(--text-color);
}

.btn-secondary {
  background: var(--secondary-bg);
  color: var(--text-color);
}

.back-btn {
  width: 100%;
  margin-top: 8px;
}

.animate-fade-up { opacity: 0; animation: fadeUp 0.4s ease forwards; }
.delay-1 { animation-delay: 0.08s; }
.delay-2 { animation-delay: 0.16s; }
.delay-3 { animation-delay: 0.24s; }
.delay-4 { animation-delay: 0.32s; }
@keyframes fadeUp { from { opacity: 0; transform: translateY(12px); } to { opacity: 1; transform: translateY(0); } }
</style>
