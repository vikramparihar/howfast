import { createRouter, createWebHistory } from "vue-router";
import { isTokenValid } from "./lib/token";
import DashboardPage from "./pages/DashboardPage.vue";
import LoginPage from "./pages/LoginPage.vue";
import ClientsPage from "./pages/ClientsPage.vue";
import TestsPage from "./pages/TestsPage.vue";
import AuditPage from "./pages/AuditPage.vue";
import TrendsPage from "./pages/TrendsPage.vue";

export const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: "/login", component: LoginPage, meta: { public: true } },
    { path: "/", redirect: "/dashboard" },
    { path: "/dashboard", component: DashboardPage },
    { path: "/clients", component: ClientsPage },
    { path: "/tests", component: TestsPage },
    { path: "/audit", component: AuditPage },
    { path: "/trends", component: TrendsPage },
  ],
});

router.beforeEach((to) => {
  if (!to.meta.public && !isTokenValid(localStorage.getItem("admin_token"))) {
    return "/login";
  }
});
