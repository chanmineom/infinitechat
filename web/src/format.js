// 展示用的小工具。

export function pad2(num) {
  return String(num).padStart(2, '0');
}

export function parseDate(value) {
  if (!value) return null;
  if (value instanceof Date) return value;
  const s = String(value).trim();
  // 后端返回 "2026-12-26 18:20:00"（Asia/Shanghai，不带时区）
  const m = s.match(/^(\d{4})-(\d{2})-(\d{2})[ T](\d{2}):(\d{2})(?::(\d{2}))?/);
  if (m) {
    return new Date(Number(m[1]), Number(m[2]) - 1, Number(m[3]), Number(m[4]), Number(m[5]), Number(m[6] || 0));
  }
  const d = new Date(s);
  return Number.isNaN(d.getTime()) ? null : d;
}

export function formatChatTime(value) {
  const d = parseDate(value);
  if (!d) return '';
  const now = new Date();
  if (d.toDateString() === now.toDateString()) {
    return `${pad2(d.getHours())}:${pad2(d.getMinutes())}`;
  }
  if (d.getFullYear() === now.getFullYear()) {
    return `${d.getMonth() + 1}/${d.getDate()}`;
  }
  return `${d.getFullYear()}/${d.getMonth() + 1}/${d.getDate()}`;
}

export function formatMessageTime(value) {
  const d = parseDate(value);
  if (!d) return value ? String(value) : '';
  return `${pad2(d.getHours())}:${pad2(d.getMinutes())}`;
}

export function formatDateTime(value) {
  const d = parseDate(value);
  if (!d) return value ? String(value) : '';
  return `${d.getFullYear()}-${pad2(d.getMonth() + 1)}-${pad2(d.getDate())} ${pad2(d.getHours())}:${pad2(d.getMinutes())}`;
}

export function messagePreview(msg) {
  if (!msg) return '';
  const body = msg.body || {};
  if (msg.type === 3) {
    return `[红包] ${body.redPacketWrapperText || '恭喜发财'}`;
  }
  if (msg.type === 1) return '[图片]';
  if (msg.type === 2) return body.content ? `[表情] ${body.content}` : '[表情]';
  const text = (body.content || '').replace(/\s+/g, ' ').trim();
  return text || '[消息]';
}

export function initialsOf(name) {
  const s = (name || '').trim();
  if (!s) return '?';
  // 中文取最后一个字更像人名缩写，英文取首字母
  if (/[\u4e00-\u9fa5]/.test(s)) return s.slice(-1);
  return s.slice(0, 2).toUpperCase();
}

const AVATAR_COLORS = [
  ['#2563eb', '#1e40af'],
  ['#7c3aed', '#5b21b6'],
  ['#059669', '#047857'],
  ['#d97706', '#b45309'],
  ['#dc2626', '#991b1b'],
  ['#0891b2', '#155e75'],
  ['#db2777', '#9d174d'],
  ['#4f46e5', '#3730a3'],
];

export function colorFor(seed) {
  const s = String(seed || '?');
  let hash = 0;
  for (let i = 0; i < s.length; i++) {
    hash = (hash * 31 + s.charCodeAt(i)) | 0;
  }
  const pair = AVATAR_COLORS[Math.abs(hash) % AVATAR_COLORS.length];
  return `linear-gradient(135deg, ${pair[0]}, ${pair[1]})`;
}

export function roleLabel(role) {
  switch (Number(role)) {
    case 0:
      return '群主';
    case 1:
      return '管理员';
    case 2:
      return '成员';
    default:
      return '';
  }
}

export function applyStatusLabel(status) {
  switch (Number(status)) {
    case 0:
      return '等待处理';
    case 1:
      return '已通过';
    case 2:
      return '已拒绝';
    case 3:
      return '已读';
    case 4:
      return '已过期';
    default:
      return '';
  }
}
