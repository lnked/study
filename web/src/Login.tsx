import { HeaderTools } from "./HeaderTools";
import { ui } from "./i18n/study";
import { useReadingLocale } from "./i18n/ReadingLanguage";
import { navigationURL } from "./routes";
import { useEffect, useRef, useState } from "react";
import { ArrowLeft, Mail, MailCheck, UserRound } from "lucide-react";
import { AuthError, logout, sendCode, verify, type Account } from "./auth";

export function Login({
  account,
  onChange,
}: {
  account: Account | null;
  onChange: (account: Account | null) => void;
}) {
  const [locale, choose] = useReadingLocale();
  const t = ui(locale);
  const [email, setEmail] = useState("");
  const [sent, setSent] = useState(false);
  const [code, setCode] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [until, setUntil] = useState(0);
  const [now, setNow] = useState(Date.now);
  const seconds = Math.max(0, Math.ceil((until - now) / 1000));
  const codeField = useRef<HTMLInputElement>(null);
  useEffect(() => {
    if (!until) return;
    const tick = window.setInterval(() => {
      const time = Date.now();
      setNow(time);
      if (time >= until) window.clearInterval(tick);
    }, 500);
    return () => window.clearInterval(tick);
  }, [until]);
  useEffect(() => {
    if (sent && !busy) codeField.current?.focus();
  }, [sent, busy]);

  function cooldown(delay: number) {
    const time = Date.now();
    setNow(time);
    setUntil(time + delay * 1000);
  }
  async function submit(action: "send" | "verify" | "logout") {
    if (busy) return;
    setBusy(true);
    setError("");
    try {
      if (action === "send") {
        await sendCode(email.trim(), locale);
        setSent(true);
        setCode("");
        cooldown(60);
      } else if (action === "verify") {
        const user = await verify(email.trim(), code, locale);
        onChange(user);
      } else {
        await logout(locale);
        onChange(null);
      }
    } catch (e) {
      if (e instanceof AuthError && e.retryAfter) cooldown(e.retryAfter);
      setError(e instanceof AuthError ? e.message : t.network);
      if (action === "verify") setCode("");
    } finally {
      setBusy(false);
    }
  }
  const retryText =
    t.retryIn + " " + Math.floor(seconds / 60) + ":" + String(seconds % 60).padStart(2, "0");
  return (
    <main lang={locale} className="login" tabIndex={-1} id="content">
      <div className="login-header">
        <a className="brand" href={navigationURL(locale, false)}>
          study<span>.</span>
        </a>
        <HeaderTools
          locale={locale}
          choose={(next) => {
            choose(next);
            setError("");
          }}
        />
      </div>
      <div className="login-card">
        <div className="stamp">{account ? <UserRound /> : sent ? <MailCheck /> : <Mail />}</div>
        {account ? (
          <>
            <h1>{t.accountTitle}</h1>
            <p>{account.email}</p>
            <a className="primary" href="/#home">
              {t.toCourse}
            </a>
            <button className="link" disabled={busy} onClick={() => submit("logout")}>
              {t.signOut}
            </button>
          </>
        ) : (
          <form
            onSubmit={(event) => {
              event.preventDefault();
              void submit(sent ? "verify" : "send");
            }}
          >
            <h1>{sent ? t.verifyMail : t.signIn}</h1>
            {sent ? (
              <>
                <p>
                  {t.sent} <strong>{email.trim()}</strong>
                </p>
                <button
                  className="link"
                  type="button"
                  disabled={busy}
                  onClick={() => {
                    setSent(false);
                    setCode("");
                    setError("");
                    cooldown(0);
                  }}
                >
                  {t.editEmail}
                </button>
                <label>
                  {t.otp}
                  <input
                    className="otp"
                    ref={codeField}
                    inputMode="numeric"
                    autoComplete="one-time-code"
                    pattern="[0-9]{6}"
                    required
                    value={code}
                    onChange={(event) => setCode(event.target.value.replace(/\D/g, "").slice(0, 6))}
                    disabled={busy}
                  />
                </label>
                <small>{t.expiry}</small>
              </>
            ) : (
              <>
                <p>{t.enterMail}</p>
                <label>
                  {t.email}
                  <input
                    type="email"
                    placeholder="name@example.com"
                    autoComplete="email"
                    required
                    maxLength={254}
                    value={email}
                    onChange={(event) => {
                      setEmail(event.target.value);
                      cooldown(0);
                      setError("");
                    }}
                    disabled={busy}
                  />
                </label>
              </>
            )}
            <button className="primary" disabled={busy || (sent ? code.length !== 6 : seconds > 0)}>
              {busy ? t.wait : sent ? t.confirm : seconds ? retryText : t.send}
            </button>
            {sent && (
              <button
                className="link"
                type="button"
                disabled={busy || seconds > 0}
                onClick={() => submit("send")}
              >
                {seconds ? retryText : t.resend}
              </button>
            )}
          </form>
        )}
        {error && <p role="alert">{error}</p>}
      </div>
      {!account && <p>{t.newUser}</p>}
      <a href={navigationURL(locale, false)} className="link">
        <ArrowLeft size={17} />
        {t.overview}
      </a>
    </main>
  );
}
