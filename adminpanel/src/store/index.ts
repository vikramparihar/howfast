import { createStore } from "vuex";
import { admin } from "./admin";
import { auth } from "./auth";

export default createStore({
  modules: { auth, admin },
});
