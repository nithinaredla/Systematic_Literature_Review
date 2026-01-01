<template>
  <q-page padding class="row justify-center">
    <q-card class="q-pa-md" style="max-width:440px; width:100%">
      <q-card-section>
        <div class="text-h6">Sign in</div>
      </q-card-section>

      <q-card-section>
        <q-form @submit.prevent="onLogin">
          <q-input v-model="email" label="Email" type="email" dense />
          <q-input v-model="password" label="Password" type="password" dense class="q-mt-sm" />
          <div class="row q-gutter-sm q-mt-md">
            <q-btn label="Login" type="submit" color="primary" />
            <q-btn flat label="Register" @click="onRegister" />
          </div>
        </q-form>
      </q-card-section>
    </q-card>
  </q-page>
</template>

<script setup>
import { ref } from "vue";
import { useRouter } from "vue-router";
import { useAuthStore } from "stores/auth";
import { useQuasar } from "quasar";

const router = useRouter();
const auth = useAuthStore();
const $q = useQuasar();

const email = ref("");
const password = ref("");

async function onLogin() {
  try {
    await auth.login(email.value, password.value);
    $q.notify({ type: "positive", message: "Logged in" });
    router.push("/dashboard");
  } catch (err) {
    console.error(err);
    $q.notify({ type: "negative", message: "Login failed" });
  }
}

async function onRegister() {
  try {
    await auth.register(email.value, password.value);
    $q.notify({ type: "positive", message: "Registered & logged in" });
    router.push("/dashboard");
  } catch (err) {
    console.error(err);
    $q.notify({ type: "negative", message: "Register failed" });
  }
}
</script>
