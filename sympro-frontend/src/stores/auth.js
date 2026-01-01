// src/stores/auth.js
import { defineStore } from "pinia";
import { api } from "boot/axios";

export const useAuthStore = defineStore("auth", {
  state: () => ({
    token: localStorage.getItem("sympro_token") || null,
    user: null,
  }),
  actions: {
    async register(email, password) {
      const res = await api.post("/api/auth/register", { email, password });
      this.token = res.data.token;
      localStorage.setItem("sympro_token", this.token);
    },
    async login(email, password) {
      const res = await api.post("/api/auth/login", { email, password });
      this.token = res.data.token;
      localStorage.setItem("sympro_token", this.token);
    },
    logout() {
      this.token = null;
      this.user = null;
      localStorage.removeItem("sympro_token");
    },
  },
});
