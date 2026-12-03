import type { Module } from "vuex";
import { apiUrl } from "../config/api";
import { isTokenValid } from "../lib/token";

export interface AuthState {
  token: string | null;
  loginError: string | null;
  loggingIn: boolean;
}

const TOKEN_KEY = "admin_token";

/** Reads the saved token, dropping it if it has already expired. */
function loadStoredToken(): string | null {
  const token = localStorage.getItem(TOKEN_KEY);
  if (token && !isTokenValid(token)) {
    localStorage.removeItem(TOKEN_KEY);
    return null;
  }
  return token;
}

export const auth: Module<AuthState, unknown> = {
  namespaced: true,
  state: (): AuthState => ({
    token: loadStoredToken(),
    loginError: null,
    loggingIn: false,
  }),
  getters: {
    isAuthenticated: (s: AuthState) => !!s.token,
    token: (s: AuthState) => s.token,
  },
  mutations: {
    SET_TOKEN(state: AuthState, token: string) {
      state.token = token;
      localStorage.setItem(TOKEN_KEY, token);
    },
    CLEAR_TOKEN(state: AuthState) {
      state.token = null;
      localStorage.removeItem(TOKEN_KEY);
    },
    SET_ERROR(state: AuthState, msg: string | null) {
      state.loginError = msg;
    },
    SET_LOGGING_IN(state: AuthState, v: boolean) {
      state.loggingIn = v;
    },
  },
  actions: {
    async login({ commit }: { commit: (m: string, p?: unknown) => void }, { username, password }: { username: string; password: string }) {
      commit("SET_LOGGING_IN", true);
      commit("SET_ERROR", null);
      try {
        const res = await fetch(apiUrl("/admin/login"), {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify({ username, password }),
        });
        const data = await res.json();
        if (!res.ok) {
          commit("SET_ERROR", data.error ?? "Login failed");
          return false;
        }
        commit("SET_TOKEN", data.token);
        return true;
      } catch {
        commit("SET_ERROR", "Network error");
        return false;
      } finally {
        commit("SET_LOGGING_IN", false);
      }
    },
    /**
     * Clears the token. By default it first asks the server to revoke it, so a
     * copied token stops working. Pass { remote: false } when the token is
     * already expired or rejected.
     */
    async logout(
      { commit, state }: { commit: (m: string) => void; state: AuthState },
      opts: { remote?: boolean } = {},
    ) {
      if ((opts.remote ?? true) && state.token) {
        try {
          await fetch(apiUrl("/admin/logout"), {
            method: "POST",
            headers: { Authorization: `Bearer ${state.token}` },
          });
        } catch {
          /* offline: the token still expires on its own */
        }
      }
      commit("CLEAR_TOKEN");
    },
  },
};
