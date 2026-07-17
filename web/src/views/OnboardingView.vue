<template>
  <div class="onboarding">
    <!-- Progress dots (slides 1-2, hidden on welcome=0 and success=3) -->
    <div class="progress-dots" v-if="currentSlide > 0 && currentSlide < 3">
      <span
        v-for="i in 2"
        :key="i"
        class="dot"
        :class="{ active: i <= currentSlide, current: i === currentSlide }"
      ></span>
    </div>

    <!-- Slides -->
    <Transition :name="slideDirection" mode="out-in">
      <WelcomeSlide
        v-if="currentSlide === 0"
        :key="0"
        :modelValue="formData.consent"
        @update:modelValue="formData.consent = $event"
      />
      <GoalChoiceSlide
        v-else-if="currentSlide === 1"
        :key="1"
        :modelValue="formData.programType"
        @update:modelValue="formData.programType = $event"
      />
      <FitnessLevelSlide
        v-else-if="currentSlide === 2"
        :key="2"
        :modelValue="formData.fitnessLevel"
        @update:modelValue="formData.fitnessLevel = $event"
      />
      <SuccessSlide
        v-else-if="currentSlide === 3"
        :key="3"
        :age="formData.age"
        :heightCm="formData.heightCm"
        :weightKg="formData.weightKg"
        :programType="formData.programType"
      />
    </Transition>

    <div v-if="error" class="error-msg">{{ error }}</div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, watch, onMounted, onUnmounted } from 'vue'
import { useRouter } from 'vue-router'
import { api } from '../api'
import { markRegistered } from '../router'
import { useTelegram } from '../composables/useTelegram'

import WelcomeSlide from './onboarding/WelcomeSlide.vue'
import GoalChoiceSlide from './onboarding/GoalChoiceSlide.vue'
import FitnessLevelSlide from './onboarding/FitnessLevelSlide.vue'
import SuccessSlide from './onboarding/SuccessSlide.vue'

const router = useRouter()
const { hapticImpact, hapticNotification, showMainButton, hideMainButton, showBackButton, hideBackButton, setClosingGuard } = useTelegram()

const currentSlide = ref(0)
const slideDirection = ref('slide-left')
const error = ref('')
const submitting = ref(false)

const CONSENT_KEY = 'privacy_consent'

const formData = reactive({
  consent: false,
  programType: '',
  fitnessLevel: '',
  // Defaults for fields not asked
  age: 25,
  heightCm: 170,
  weightKg: 70,
  gender: 'male' as string,
  trainingAccess: 'home',
  daysPerWeek: 3,
  sessionDuration: 35,
  preferredTime: 'evening',
  painLocations: [] as string[],
  painLevel: 0,
  diagnoses: [] as string[],
  equipment: [] as string[],
})

const mainButtonLabels = [
  'Начать',            // 0: welcome
  'Далее',             // 1: goal choice
  'Готово',            // 2: fitness level → submit
  'Поехали! 💪',      // 3: success
]

function canProceed(): boolean {
  switch (currentSlide.value) {
    case 0: return formData.consent
    case 1: return formData.programType !== ''
    case 2: return formData.fitnessLevel !== ''
    default: return true
  }
}

function next() {
  if (!canProceed()) {
    hapticNotification('error')
    if (currentSlide.value === 0) error.value = 'Необходимо согласие для продолжения'
    else if (currentSlide.value === 1) error.value = 'Выбери направление'
    else if (currentSlide.value === 2) error.value = 'Выбери уровень'
    return
  }
  error.value = ''
  hapticImpact('light')

  if (currentSlide.value === 2) {
    submitRegistration()
    return
  }

  if (currentSlide.value === 3) {
    router.replace('/')
    return
  }

  slideDirection.value = 'slide-left'
  currentSlide.value++
}

function back() {
  if (currentSlide.value > 0 && currentSlide.value < 3) {
    error.value = ''
    slideDirection.value = 'slide-right'
    currentSlide.value--
    hapticImpact('light')
  }
}

async function submitRegistration() {
  if (submitting.value) return
  submitting.value = true
  error.value = ''

  // Build goals from programType
  const goals = [formData.programType]

  try {
    await api.register({
      age: formData.age,
      height_cm: formData.heightCm,
      weight_kg: formData.weightKg,
      gender: formData.gender as 'male' | 'female',
      fitness_level: formData.fitnessLevel as 'beginner' | 'intermediate' | 'advanced',
      goals,
      training_access: formData.trainingAccess,
      has_pain: formData.painLocations.length > 0,
      pain_locations: formData.painLocations,
      pain_level: formData.painLevel,
      diagnoses: formData.diagnoses,
      days_per_week: formData.daysPerWeek,
      session_duration: formData.sessionDuration,
      preferred_time: formData.preferredTime,
      equipment: formData.equipment,
    })
    try { localStorage.setItem(CONSENT_KEY, '1') } catch { /* ignore */ }
    markRegistered()
    slideDirection.value = 'slide-left'
    currentSlide.value = 3
  } catch (e: any) {
    error.value = e.message
    hapticNotification('error')
  } finally {
    submitting.value = false
  }
}

// MainButton and BackButton management
const nextRef = next
const backRef = back

function updateButtons() {
  showMainButton(mainButtonLabels[currentSlide.value], nextRef)
  if (currentSlide.value > 0 && currentSlide.value < 3) {
    showBackButton(backRef)
  } else {
    hideBackButton()
  }
}

watch(currentSlide, updateButtons)

onMounted(async () => {
  // Guard against accidental "Закрыть" — the Mini App close button has been
  // a major source of bounce during onboarding.
  setClosingGuard(true)

  // Don't re-ask consent from returning users who already accepted.
  try { if (localStorage.getItem(CONSENT_KEY) === '1') formData.consent = true } catch { /* ignore */ }

  // Pre-fill from existing profile
  try {
    const profile = await api.getProfile()
    if (profile) {
      formData.fitnessLevel = profile.fitness_level || ''
      formData.age = profile.age || 25
      formData.heightCm = profile.height_cm || 170
      formData.weightKg = profile.weight_kg || 70
      formData.gender = profile.gender || 'male'
      formData.trainingAccess = profile.training_access || 'home'
      formData.daysPerWeek = profile.days_per_week || 3
      formData.sessionDuration = profile.session_duration || 35
      formData.preferredTime = profile.preferred_time || 'evening'
      formData.painLocations = profile.pain_locations || []
      formData.painLevel = profile.pain_level || 0
      formData.diagnoses = profile.diagnoses || []
      // Derive programType from goals if available
      if (profile.goals?.includes('lfk')) formData.programType = 'lfk'
      else if (profile.goals?.includes('training')) formData.programType = 'training'
    }
  } catch {
    // No profile yet
  }
  updateButtons()
})

// Once the user reaches the success slide, registration is committed and there's
// nothing left to lose — release the guard so they can leave freely.
watch(currentSlide, (slide) => {
  if (slide === 3) setClosingGuard(false)
})

onUnmounted(() => {
  hideMainButton()
  hideBackButton()
  setClosingGuard(false)
})
</script>

<style scoped>
.onboarding {
  min-height: 80vh;
  display: flex;
  flex-direction: column;
  padding: 16px;
}

.progress-dots {
  display: flex;
  justify-content: center;
  gap: 6px;
  margin-bottom: 20px;
}

.dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background: var(--secondary-bg);
  transition: all 0.3s ease;
}

.dot.active {
  background: var(--button-color);
}

.dot.current {
  width: 24px;
  border-radius: 4px;
}

.error-msg {
  text-align: center;
  color: #ff3b30;
  font-size: 14px;
  margin-top: 12px;
}

/* Slide transitions */
.slide-left-enter-active,
.slide-left-leave-active,
.slide-right-enter-active,
.slide-right-leave-active {
  transition: all 0.3s ease;
}

.slide-left-enter-from { transform: translateX(40px); opacity: 0; }
.slide-left-leave-to { transform: translateX(-40px); opacity: 0; }
.slide-right-enter-from { transform: translateX(-40px); opacity: 0; }
.slide-right-leave-to { transform: translateX(40px); opacity: 0; }
</style>
