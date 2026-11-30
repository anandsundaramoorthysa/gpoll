import { createContext, useContext, useMemo, useState } from "react";
import { api, setToken, getToken } from "../api/client";

const AuthContext = createContext(null);

export function AuthProvider({ children }) {
  const [token, setTok] = useState(getToken());

  const value = useMemo(
    () => ({
      isAuthed: Boolean(token),
      async login(email, password) {
        const { token: t } = await api.login(email, password);
        setToken(t);
        setTok(t);
      },
      async signup(email, password) {
        const { token: t } = await api.signup(email, password);
        setToken(t);
        setTok(t);
      },
      logout() {
        setToken(null);
        setTok(null);
      },
    }),
    [token]
  );

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
}

export function useAuth() {
  const ctx = useContext(AuthContext);
  if (!ctx) throw new Error("useAuth must be used within AuthProvider");
  return ctx;
}
