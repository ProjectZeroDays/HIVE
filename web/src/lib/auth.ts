const TOKEN_KEY = "hive_token";
const COOKIE_MAX_AGE = 7 * 24 * 60 * 60;

export interface CurrentUser {
  id: string;
  name: string;
  username: string;
  email: string;
  avatar: string;
  role: string;
}

export interface SupabaseConfig {
  url: string;
  anonKey: string;
}

let supabaseClient: unknown = null;

export const getSupabaseClient = () => {
  if (typeof window === "undefined") return null;
  if (!process.env.NEXT_PUBLIC_SUPABASE_URL || !process.env.NEXT_PUBLIC_SUPABASE_ANON_KEY) {
    return null;
  }
  if (!supabaseClient) {
    // eslint-disable-next-line @typescript-eslint/no-var-requires
    const { createClient } = require("@supabase/supabase-js");
    supabaseClient = createClient(
      process.env.NEXT_PUBLIC_SUPABASE_URL,
      process.env.NEXT_PUBLIC_SUPABASE_ANON_KEY
    );
  }
  return supabaseClient;
};

export const auth = {
  getToken(): string | null {
    if (typeof window === "undefined") return null;
    return localStorage.getItem(TOKEN_KEY) ?? (process.env.NEXT_PUBLIC_MOCK === "1" ? "mock-demo" : null);
  },

  setToken(token: string): void {
    localStorage.setItem(TOKEN_KEY, token);
    document.cookie = `${TOKEN_KEY}=${encodeURIComponent(token)}; path=/; max-age=${COOKIE_MAX_AGE}; SameSite=Lax`;
  },

  clearToken(): void {
    localStorage.removeItem(TOKEN_KEY);
    document.cookie = `${TOKEN_KEY}=; path=/; max-age=0`;
  },

  getCurrentUser(): CurrentUser | null {
    const token = this.getToken();
    if (!token) return null;
    try {
      const parts = token.split(".");
      if (parts.length !== 3) return null;
      const payload = JSON.parse(atob(parts[1].replace(/-/g, "+").replace(/_/g, "/")));
      const username: string = payload.sub ?? "HIVE";
      return { id: "1", name: username, username, email: "", avatar: "", role: "operator" };
    } catch {
      return null;
    }
  },

  async signInWithSupabase(): Promise<void> {
    const client = getSupabaseClient();
    if (!client) throw new Error("Supabase not configured");
    
    const { error } = await (client as { auth: { signInWithOAuth: (opts: unknown) => Promise<{ error: Error | null }> } }).auth.signInWithOAuth({
      provider: "google",
      options: {
        redirectTo: typeof window !== "undefined" ? window.location.origin : undefined,
      },
    });
    if (error) throw error;
  },

  async signInWithEmail(email: string, password: string): Promise<void> {
    const client = getSupabaseClient();
    if (!client) throw new Error("Supabase not configured");
    
    const { error } = await (client as { auth: { signInWithPassword: (opts: unknown) => Promise<{ error: Error | null }> } }).auth.signInWithPassword({ email, password });
    if (error) throw error;
  },

  async signInWithMagicLink(email: string): Promise<void> {
    const client = getSupabaseClient();
    if (!client) throw new Error("Supabase not configured");
    
    const { error } = await (client as { auth: { signInWithOtp: (opts: unknown) => Promise<{ error: Error | null }> } }).auth.signInWithOtp({
      email,
      options: {
        emailRedirectTo: typeof window !== "undefined" ? window.location.origin : undefined,
      },
    });
    if (error) throw error;
  },

  async exchangeSupabaseToken(supabaseToken: string): Promise<string> {
    const res = await fetch("/api/auth/supabase/login", {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
      },
      body: JSON.stringify({ token: supabaseToken }),
    });
    
    if (!res.ok) {
      const err = await res.json();
      throw new Error(err.error || "Supabase token exchange failed");
    }
    
    const data = await res.json();
    this.setToken(data.token);
    return data.token;
  },

  async signOut(): Promise<void> {
    const client = getSupabaseClient();
    if (client) {
      await (client as { auth: { signOut: () => Promise<void> } }).auth.signOut();
    }
    this.clearToken();
  },
};