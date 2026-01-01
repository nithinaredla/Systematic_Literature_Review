// src/main.js
import { createApp } from "vue";
import { createPinia } from "pinia";
import App from "./App.vue";
import router from "./router";
import { Quasar, Notify } from "quasar";
import quasarUserOptions from "./quasar-user-options";
import axiosBoot from "./boot/axios"; // not a true Quasar boot file - used directly

const app = createApp(App);
app.use(createPinia());

app.use(router);
app.use(Quasar, { ...quasarUserOptions, plugins: { Notify } });

// call axios boot to register globalProperties
axiosBoot({ app });

app.mount("#app");
