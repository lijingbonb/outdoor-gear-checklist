import React, { createContext, useContext, useState } from 'react';
import { api, getToken, setToken } from '../lib/api';

const AuthContext = createContext(null);

export function AuthProvider({ children }) {
  const [token, setTok] = useState(() => getToken());
  const [user, setUser] = useState(() => {
    try {
      return JSON.parse(localStorage.getItem('user') || 'null');
    } catch {
      return null;
    }
  });

  const applyAuth = ({ token, user }) => {
    setToken(token);
    setTok(token);
    localStorage.setItem('user', JSON.stringify(user));
    setUser(user);
  };

  const login = async (email, password) => {
    const r = await api.login(email, password);
    applyAuth(r);
    return r;
  };

  const register = async (email, password) => {
    const r = await api.register(email, password);
    applyAuth(r);
    return r;
  };

  const logout = () => {
    setToken(null);
    setTok(null);
    localStorage.removeItem('user');
    setUser(null);
  };

  return (
    <AuthContext.Provider value={{ token, user, isLoggedIn: !!token, login, register, logout }}>
      {children}
    </AuthContext.Provider>
  );
}

export const useAuth = () => useContext(AuthContext);
