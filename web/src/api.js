// 与后端交互的封装：统一处理响应包裹、鉴权头、以及 18 位雪花 ID 的精度问题。

const API_BASE = import.meta.env.VITE_API_BASE || '/api';

// JS 的 Number 只有 53 位精度，18 位 ID 直接当 number 会被舍入。
// 请求体用 RawJson 把 ID 以原始数字写出；响应体解析前把 16 位以上整数改成字符串。
export class RawJson {
  constructor(text) {
    this.text = text;
  }
}

export const raw = (value) => new RawJson(String(value));

export function encode(value) {
  if (value instanceof RawJson) return value.text;
  if (Array.isArray(value)) return '[' + value.map(encode).join(',') + ']';
  if (value && typeof value === 'object') {
    const parts = [];
    for (const [key, val] of Object.entries(value)) {
      if (val === undefined) continue;
      parts.push(JSON.stringify(key) + ':' + encode(val));
    }
    return '{' + parts.join(',') + '}';
  }
  return JSON.stringify(value);
}

export function parseJson(text) {
  let out = '';
  let inString = false;
  let escape = false;
  for (let i = 0; i < text.length; i++) {
    const ch = text[i];
    if (inString) {
      out += ch;
      if (escape) escape = false;
      else if (ch === '\\') escape = true;
      else if (ch === '"') inString = false;
      continue;
    }
    if (ch === '"') {
      inString = true;
      out += ch;
      continue;
    }
    if (ch === '-' || (ch >= '0' && ch <= '9')) {
      let j = i;
      let token = '';
      if (ch === '-') {
        token += ch;
        j++;
      }
      while (j < text.length && /[0-9eE.+-]/.test(text[j])) {
        token += text[j];
        j++;
      }
      if (/^-?\d+$/.test(token) && token.replace('-', '').length >= 16) {
        out += '"' + token + '"';
      } else {
        out += token;
      }
      i = j - 1;
      continue;
    }
    out += ch;
  }
  return JSON.parse(out);
}

export class ApiError extends Error {
  constructor(message, code, httpStatus) {
    super(message);
    this.name = 'ApiError';
    this.code = code;
    this.httpStatus = httpStatus;
  }
}

let refreshHandler = null;

// App 注入刷新回调：请求收到 401 时尝试刷新 token 并重试一次。
export function setRefreshHandler(handler) {
  refreshHandler = handler;
}

export async function api(method, path, opts = {}) {
  let token = opts.token;
  let retried = false;
  for (;;) {
    try {
      return await requestOnce(method, path, { ...opts, token });
    } catch (err) {
      if (!retried && err instanceof ApiError && err.httpStatus === 401 && token && refreshHandler) {
        retried = true;
        const nextToken = await refreshHandler();
        if (nextToken) {
          token = nextToken;
          continue;
        }
      }
      throw err;
    }
  }
}

async function requestOnce(method, path, opts = {}) {
  const { token, query, body } = opts;
  let url = API_BASE.replace(/\/+$/, '') + (path.startsWith('/') ? path : '/' + path);

  if (query) {
    const qs = new URLSearchParams();
    for (const [key, value] of Object.entries(query)) {
      if (value === undefined || value === null || value === '') continue;
      qs.append(key, String(value));
    }
    const qsText = qs.toString();
    if (qsText) url += '?' + qsText;
  }

  const headers = {};
  const init = { method, headers };
  if (body !== undefined) {
    headers['Content-Type'] = 'application/json';
    init.body = encode(body);
  }
  if (token) headers['Authorization'] = 'Bearer ' + token;

  const res = await fetch(url, init);
  const text = await res.text();
  let parsed;
  if (!text) {
    parsed = null;
  } else {
    try {
      parsed = parseJson(text);
    } catch {
      parsed = text;
    }
  }

  if (!res.ok) {
    const message = parsed && typeof parsed === 'object' && parsed.message ? parsed.message : `HTTP ${res.status}`;
    const code = parsed && typeof parsed === 'object' && parsed.code !== undefined ? parsed.code : res.status;
    throw new ApiError(message, code, res.status);
  }

  if (parsed && typeof parsed === 'object' && !Array.isArray(parsed) && 'code' in parsed && parsed.code !== 200) {
    throw new ApiError(parsed.message || `code=${parsed.code}`, parsed.code, res.status);
  }

  if (parsed && typeof parsed === 'object' && !Array.isArray(parsed) && 'data' in parsed) {
    return parsed.data;
  }
  return parsed;
}

const SESSION_KEY = 'infinitechat.session';

export function loadSession() {
  try {
    const rawText = localStorage.getItem(SESSION_KEY);
    const data = rawText ? JSON.parse(rawText) : null;
    if (data && data.userId && data.token) {
      // 老数据里 userId 可能是 number，统一转字符串
      data.userId = String(data.userId);
      return data;
    }
    return null;
  } catch {
    return null;
  }
}

export function saveSession(data) {
  const session = {
    userId: data.userId !== undefined ? String(data.userId) : '',
    token: data.token || '',
    refreshToken: data.refreshToken || '',
    nickname: data.nickname || '',
    account: data.account || '',
    avatar: data.avatar || '',
    gender: data.gender ?? 2,
    description: data.description || '',
    wsServerUri: data.wsServerUri || '',
  };
  localStorage.setItem(SESSION_KEY, JSON.stringify(session));
  return session;
}

export function clearSession() {
  localStorage.removeItem(SESSION_KEY);
}
