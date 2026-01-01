// src/router/index.js
import { route } from "quasar/wrappers";
import { createRouter, createWebHistory } from "vue-router";

export default route(function () {
  const Router = createRouter({
    history: createWebHistory(),
    routes: [
      {
        path: "/",
        component: () => import("layouts/MainLayout.vue"),
        children: [
          { path: "login", component: () => import("pages/LoginPage.vue") },
          { path: "dashboard", component: () => import("pages/DashboardPage.vue") },
          { path: "upload", component: () => import("pages/UploadProject.vue") },
          { path: "", redirect: "login" }, // default path
        ],
      },
      {
        path: "/:catchAll(.*)*",
        redirect: "/login", // handle 404
      },
    ],
  });

  // Navigation guard
  Router.beforeEach((to, from, next) => {
    const publicPages = ["/login"];
    const authRequired = !publicPages.includes(to.path);
    const token = localStorage.getItem("sympro_token");

    if (authRequired && !token) {
      return next("/login");
    }
    next();
  });

  return Router;
});
