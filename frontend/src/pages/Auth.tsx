import { useState, type FormEvent } from "react";
import { Link, Navigate, useSearchParams } from "react-router-dom";
import { api, type User } from "../api";
import { Notice } from "../components";
import { useShop } from "../state";

/** One form for both pages: /login and /register. */
export default function Auth({ register }: { register?: boolean }) {
  const { user, setUser } = useShop();
  const [params] = useSearchParams();
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  // Where to go afterwards. Only pages of this site are allowed, never another website.
  const wanted = params.get("next") ?? "/";
  const next = /^\/(?![/\\])/.test(wanted) ? wanted : "/";
  if (user) return <Navigate to={next} replace />;

  const submit = async (e: FormEvent<HTMLFormElement>) => {
    e.preventDefault();
    const body = Object.fromEntries(new FormData(e.currentTarget));
    setBusy(true);
    setError("");
    try {
      setUser((await api<{ user: User }>(register ? "/api/auth/register" : "/api/auth/login", { body })).user);
    } catch (err) {
      setError((err as Error).message);
      setBusy(false);
    }
  };
  const other = `?next=${encodeURIComponent(next)}`;
  return (
    <main className="wrap">
      <form className="auth" onSubmit={submit}>
        <h1>{register ? "Create an account" : "Log in"}</h1>
        {register && <p className="muted">This is a demo. A made-up email works, and please don't reuse a real password.</p>}
        {register && <label>Name<input name="name" required maxLength={60} autoComplete="name" /></label>}
        <label>Email<input name="email" type="email" required autoComplete="email" /></label>
        <label>Password<input name="password" type="password" required minLength={register ? 8 : undefined} autoComplete={register ? "new-password" : "current-password"} />
          {register && <small>At least 8 characters</small>}</label>
        {error && <Notice>{error}</Notice>}
        <button className="button" disabled={busy}>{busy ? "One moment…" : register ? "Create account" : "Log in"}</button>
        <p className="muted">{register ? <>Already have an account? <Link to={`/login${other}`}>Log in</Link></> : <>New here? <Link to={`/register${other}`}>Create an account</Link></>}</p>
      </form>
    </main>
  );
}
