import { useEffect, useRef, useState } from 'react';
import { Send, Mail, Lock, User, KeyRound, ShieldCheck } from 'lucide-react';
import { api } from '../api.js';

export default function LoginScreen({ onLogin }) {
  const [mode, setMode] = useState('login'); // login | register
  const [loginType, setLoginType] = useState('password'); // password | code
  const [account, setAccount] = useState('');
  const [password, setPassword] = useState('');
  const [confirmPassword, setConfirmPassword] = useState('');
  const [code, setCode] = useState('');
  const [nickname, setNickname] = useState('');
  const [error, setError] = useState('');
  const [hint, setHint] = useState('');
  const [loading, setLoading] = useState(false);
  const [sending, setSending] = useState(false);
  const [countdown, setCountdown] = useState(0);
  const timerRef = useRef(null);

  useEffect(() => () => {
    if (timerRef.current) clearInterval(timerRef.current);
  }, []);

  const startCountdown = () => {
    setCountdown(60);
    if (timerRef.current) clearInterval(timerRef.current);
    timerRef.current = setInterval(() => {
      setCountdown((n) => {
        if (n <= 1) {
          clearInterval(timerRef.current);
          timerRef.current = null;
          return 0;
        }
        return n - 1;
      });
    }, 1000);
  };

  const needCode = mode === 'register' || loginType === 'code';

  const sendCaptcha = async () => {
    if (!account.trim()) {
      setError('请先填写账号');
      return;
    }
    setError('');
    setHint('');
    setSending(true);
    try {
      const msg = await api('GET', '/user/sendCaptcha', { query: { account: account.trim() } });
      startCountdown();
      setHint(typeof msg === 'string' && msg ? msg : '验证码已发送');
    } catch (err) {
      setError(err.message || '发送失败');
    } finally {
      setSending(false);
    }
  };

  const submit = async (e) => {
    e.preventDefault();
    setError('');
    setHint('');
    if (!account.trim()) {
      setError('请输入账号');
      return;
    }
    setLoading(true);
    try {
      let data;
      if (mode === 'register') {
        if (!password) throw new Error('请输入密码');
        if (password !== confirmPassword) throw new Error('两次输入的密码不一致');
        if (!code.trim()) throw new Error('请输入验证码');
        if (!nickname.trim()) throw new Error('请输入昵称');
        data = await api('POST', '/user/register', {
          body: {
            account: account.trim(),
            password,
            confirmPassword,
            code: code.trim(),
            nickname: nickname.trim(),
          },
        });
      } else if (loginType === 'code') {
        if (!code.trim()) throw new Error('请输入验证码');
        data = await api('POST', '/user/loginCode', {
          body: { account: account.trim(), code: code.trim() },
        });
      } else {
        if (!password) throw new Error('请输入密码');
        data = await api('POST', '/user/loginPassword', {
          body: { account: account.trim(), password },
        });
      }
      if (data && data.token) {
        onLogin(data);
      } else {
        setError('登录失败：响应缺少 token');
      }
    } catch (err) {
      setError(err.message || '操作失败');
    } finally {
      setLoading(false);
    }
  };

  const switchMode = (next) => {
    setMode(next);
    setError('');
    setHint('');
  };

  return (
    <div className="login-page">
      <div className="login-glow" />
      <form className="login-card" onSubmit={submit}>
        <div className="login-logo">
          <Send size={30} strokeWidth={2.2} />
        </div>
        <h1>InfiniteChat</h1>
        <p className="login-sub">简单、快速、安全的即时通讯</p>

        <div className="login-tabs">
          <button type="button" className={mode === 'login' ? 'active' : ''} onClick={() => switchMode('login')}>
            登录
          </button>
          <button type="button" className={mode === 'register' ? 'active' : ''} onClick={() => switchMode('register')}>
            注册
          </button>
        </div>

        {mode === 'login' && (
          <div className="login-kind">
            <button
              type="button"
              className={loginType === 'password' ? 'active' : ''}
              onClick={() => { setLoginType('password'); setError(''); setHint(''); }}
            >
              密码登录
            </button>
            <button
              type="button"
              className={loginType === 'code' ? 'active' : ''}
              onClick={() => { setLoginType('code'); setError(''); setHint(''); }}
            >
              验证码登录
            </button>
          </div>
        )}

        <label className="login-field">
          <Mail size={17} />
          <input
            value={account}
            onChange={(e) => setAccount(e.target.value)}
            placeholder="邮箱或手机号"
            autoComplete="username"
            autoFocus
          />
        </label>

        {needCode && (
          <label className="login-field">
            <KeyRound size={17} />
            <input
              value={code}
              onChange={(e) => setCode(e.target.value)}
              placeholder="6 位验证码"
              inputMode="numeric"
              autoComplete="one-time-code"
            />
            <button type="button" className="code-btn" onClick={sendCaptcha} disabled={sending || countdown > 0}>
              {sending ? '发送中…' : countdown > 0 ? `${countdown}s` : '发送验证码'}
            </button>
          </label>
        )}

        {mode === 'register' && (
          <label className="login-field">
            <User size={17} />
            <input
              value={nickname}
              onChange={(e) => setNickname(e.target.value)}
              placeholder="昵称"
              autoComplete="nickname"
            />
          </label>
        )}

        {(!needCode || mode === 'register') && (
          <label className="login-field">
            <Lock size={17} />
            <input
              type="password"
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              placeholder="密码"
              autoComplete={mode === 'register' ? 'new-password' : 'current-password'}
            />
          </label>
        )}

        {mode === 'register' && (
          <label className="login-field">
            <ShieldCheck size={17} />
            <input
              type="password"
              value={confirmPassword}
              onChange={(e) => setConfirmPassword(e.target.value)}
              placeholder="确认密码"
              autoComplete="new-password"
            />
          </label>
        )}

        {error && <div className="login-error">{error}</div>}
        {!error && hint && <div className="login-hint">{hint}</div>}

        <button className="login-submit" type="submit" disabled={loading}>
          {loading ? '请稍候…' : mode === 'register' ? '注册并登录' : '登录'}
        </button>

        <p className="login-footnote">
          {mode === 'register'
            ? '注册成功后会自动登录；验证码有效期为 5 分钟，且只能使用一次。'
            : '登录后 token 会保存在浏览器本地，刷新页面仍保持登录状态。'}
        </p>
      </form>
    </div>
  );
}
