import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import {
  api, clearSession, encode, loadSession, parseJson, raw, saveSession, setRefreshHandler,
} from './api.js';
import LoginScreen from './components/LoginScreen.jsx';
import Sidebar from './components/Sidebar.jsx';
import ChatView, { EmptyChat } from './components/ChatView.jsx';
import {
  AddFriendModal,
  CreateGroupModal,
  FriendDetailModal,
  GroupInfoModal,
  NotificationsModal,
  RedPacketOpenModal,
  RedPacketSendModal,
  SettingsModal,
  describeNotification,
} from './components/Modals.jsx';
import { messagePreview } from './format.js';

function timeValue(value) {
  if (!value) return 0;
  let text = String(value);
  if (/^\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2}$/.test(text)) {
    text = text.replace(' ', 'T') + '+08:00';
  }
  const ms = new Date(text).getTime();
  return Number.isNaN(ms) ? 0 : ms;
}

function sortMessages(list) {
  return list.slice().sort((a, b) => timeValue(a.createdTime) - timeValue(b.createdTime));
}

function toBackendTime(value) {
  if (!value) return '';
  let text = String(value);
  if (/^\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2}$/.test(text)) return text;
  if (/^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}/.test(text)) {
    const base = text.replace('T', ' ').slice(0, 19);
    return base;
  }
  return '';
}

function messageSignature(m) {
  return [
    m.senderId ?? '',
    m.type ?? '',
    m.createdTime || '',
    m.body?.content || '',
    m.body?.redPacketId || '',
  ].join('|');
}

function mapHistoryItems(items, chat) {
  return (items || []).map((item, index) => ({
    sessionId: chat.sessionId,
    sessionType: chat.sessionType,
    senderId: item.senderId !== undefined ? String(item.senderId) : '',
    type: item.type,
    body: item.body || {},
    createdTime: item.createdTime,
    nickname: item.name,
    avatar: item.avatar,
    messageId: '',
    clientMessageId: '',
    _localStatus: 'sent',
    _key: `history-${chat.sessionId}-${item.createdTime || ''}-${item.senderId ?? ''}-${index}`,
  }));
}

export default function App() {
  const [session, setSession] = useState(() => loadSession());
  const [friends, setFriends] = useState([]);
  const [groups, setGroups] = useState([]);
  const [applies, setApplies] = useState([]);
  const [offline, setOffline] = useState([]);
  const [applyUnread, setApplyUnread] = useState(0);
  const [notifUnread, setNotifUnread] = useState(0);
  const [unreadMap, setUnreadMap] = useState({});
  const [messagesBySession, setMessagesBySession] = useState({});
  const [lastMessages, setLastMessages] = useState({});
  const [selected, setSelected] = useState(null);
  const [sidebarTab, setSidebarTab] = useState('chats');
  const [search, setSearch] = useState('');
  const [wsStatus, setWsStatus] = useState('disconnected');
  const [modal, setModal] = useState(null);
  const [toasts, setToasts] = useState([]);
  const [loadingOlder, setLoadingOlder] = useState(false);

  const wsRef = useRef(null);
  const selectedRef = useRef(null);
  const sessionRef = useRef(session);
  const historyLoadedRef = useRef({});
  const loadContactsRef = useRef(null);

  useEffect(() => {
    selectedRef.current = selected;
  }, [selected]);

  useEffect(() => {
    sessionRef.current = session;
  }, [session]);

  const toast = useCallback((text, kind = 'info') => {
    const id = `${Date.now()}-${Math.random().toString(36).slice(2)}`;
    setToasts((prev) => [...prev, { id, text, kind }]);
    setTimeout(() => {
      setToasts((prev) => prev.filter((item) => item.id !== id));
    }, 3200);
  }, []);

  const closeModal = useCallback(() => setModal(null), []);

  const resetAppState = useCallback(() => {
    setFriends([]);
    setGroups([]);
    setApplies([]);
    setOffline([]);
    setApplyUnread(0);
    setNotifUnread(0);
    setUnreadMap({});
    setMessagesBySession({});
    setLastMessages({});
    setSelected(null);
    setSearch('');
    setSidebarTab('chats');
    setModal(null);
    setLoadingOlder(false);
    historyLoadedRef.current = {};
  }, []);

  // ---------------------------------------------------------------- 会话变更
  const handleLogin = useCallback(
    (data) => {
      const next = saveSession(data);
      setSession(next);
      toast(`欢迎，${next.nickname || next.account || '新用户'}`);
    },
    [toast],
  );

  const handleLogout = useCallback(async () => {
    if (session && session.token) {
      try {
        await api('POST', '/user/logout', {
          token: session.token,
          body: { userId: raw(session.userId) },
        });
      } catch {
        // 即使登出接口失败也清本地状态
      }
    }
    clearSession();
    resetAppState();
    setSession(null);
  }, [session, resetAppState]);

  // token 过期时自动用 refreshToken 换新 token，由 api.js 在 401 时调用
  useEffect(() => {
    setRefreshHandler(async () => {
      const current = sessionRef.current;
      if (!current || !current.refreshToken) {
        clearSession();
        resetAppState();
        setSession(null);
        return null;
      }
      try {
        const nextToken = await api('POST', '/user/auth/refresh', {
          body: { refreshToken: current.refreshToken },
        });
        if (!nextToken) throw new Error('empty token');
        const next = { ...current, token: nextToken };
        saveSession(next);
        setSession(next);
        return nextToken;
      } catch {
        clearSession();
        resetAppState();
        setSession(null);
        toast('登录已过期，请重新登录', 'error');
        return null;
      }
    });
    return () => setRefreshHandler(null);
  }, [resetAppState, toast]);

  // ---------------------------------------------------------------- 拉取数据
  const loadContacts = useCallback(async (token, userId) => {
    const results = await Promise.allSettled([
      api('GET', `/contact/${userId}/friend`, { token, query: { pageNum: 1, pageSize: 100 } }),
      api('GET', `/group/user/${userId}`, { token, query: { pageNum: 1, pageSize: 100 } }),
      api('GET', `/contact/${userId}/apply`, { token, query: { pageNum: 1, pageSize: 50 } }),
      api('GET', '/offline/data', { token, query: { userId } }),
      api('GET', `/contact/${userId}/applyCount`, { token }),
      api('GET', `/offline/notification/${userId}/unread/count`, { token }),
    ]);
    const [friendsRes, groupsRes, appliesRes, offlineRes, applyCountRes, notifCountRes] = results;

    if (friendsRes.status === 'fulfilled') setFriends(friendsRes.value?.list || []);
    if (groupsRes.status === 'fulfilled') setGroups(groupsRes.value?.list || []);
    if (appliesRes.status === 'fulfilled') setApplies(appliesRes.value?.list || []);
    if (applyCountRes.status === 'fulfilled') setApplyUnread(Number(applyCountRes.value?.count) || 0);
    if (notifCountRes.status === 'fulfilled') setNotifUnread(Number(notifCountRes.value?.count) || 0);

    if (offlineRes.status === 'fulfilled') {
      const arr = Array.isArray(offlineRes.value) ? offlineRes.value : [];
      setOffline(arr);
      setUnreadMap((prev) => {
        const next = { ...prev };
        for (const item of arr) {
          const sid = String(item.sessionId);
          if (!(sid in next)) next[sid] = Number(item.count) || 0;
        }
        return next;
      });
    }
  }, []);

  useEffect(() => {
    loadContactsRef.current = loadContacts;
  }, [loadContacts]);

  const refreshCounts = useCallback(async () => {
    if (!session) return;
    const [a, n] = await Promise.allSettled([
      api('GET', `/contact/${session.userId}/applyCount`, { token: session.token }),
      api('GET', `/offline/notification/${session.userId}/unread/count`, { token: session.token }),
    ]);
    if (a.status === 'fulfilled') setApplyUnread(Number(a.value?.count) || 0);
    if (n.status === 'fulfilled') setNotifUnread(Number(n.value?.count) || 0);
  }, [session]);

  useEffect(() => {
    if (!session) return;
    loadContacts(session.token, session.userId);
  }, [session, loadContacts]);

  useEffect(() => {
    if (!session) return;
    if (sidebarTab === 'applies' || sidebarTab === 'contacts') {
      loadContacts(session.token, session.userId);
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [sidebarTab]);

  // ---------------------------------------------------------------- WebSocket
  const handleWsMessage = useCallback(
    (data) => {
      if (typeof data !== 'string') return;
      if (data === 'pong') return;
      let msg;
      try {
        msg = parseJson(data);
      } catch {
        return;
      }
      if (!msg || typeof msg !== 'object') return;

      if (msg.type === 'ERROR') {
        toast(msg.errorMessage || `消息发送失败（${msg.errorCode}）`, 'error');
        if (msg.clientMessageId) {
          setMessagesBySession((prev) => {
            for (const [sid, list] of Object.entries(prev)) {
              if (list.some((m) => m.clientMessageId === msg.clientMessageId)) {
                return {
                  ...prev,
                  [sid]: list.map((m) =>
                    m.clientMessageId === msg.clientMessageId ? { ...m, _localStatus: 'failed' } : m,
                  ),
                };
              }
            }
            return prev;
          });
        }
        return;
      }

      // 系统通知（好友申请、新会话、群聊变更等）：刷新会话与计数，不作为聊天消息处理
      if (typeof msg.type === 'number' && msg.type >= 100) {
        toast(describeNotification(msg), 'info');
        const current = sessionRef.current;
        setNotifUnread((prev) => prev + 1);
        if (msg.type === 104 && msg.sessionId
          && selectedRef.current
          && String(selectedRef.current.sessionId) === String(msg.sessionId)) {
          setSelected(null);
        }
        if (current && loadContactsRef.current) {
          loadContactsRef.current(current.token, current.userId);
        }
        return;
      }

      const sid = String(msg.sessionId);
      setMessagesBySession((prev) => {
        const list = prev[sid] || [];
        if (msg.clientMessageId) {
          const index = list.findIndex((m) => m.clientMessageId === msg.clientMessageId);
          if (index !== -1) {
            const next = list.slice();
            next[index] = { ...next[index], ...msg, _localStatus: 'sent' };
            return { ...prev, [sid]: next };
          }
        }
        if (msg.messageId && list.some((m) => String(m.messageId) === String(msg.messageId))) {
          return prev;
        }
        return { ...prev, [sid]: [...list, msg] };
      });
      setLastMessages((prev) => ({ ...prev, [sid]: msg }));
      if (!selectedRef.current || String(selectedRef.current.sessionId) !== sid) {
        setUnreadMap((prev) => ({ ...prev, [sid]: (prev[sid] || 0) + 1 }));
      }
    },
    [toast],
  );

  useEffect(() => {
    if (!session || !session.userId) return undefined;

    let disposed = false;
    let ws = null;
    let pingTimer = null;
    let reconnectTimer = null;
    let attempts = 0;

    const connect = () => {
      if (disposed) return;
      const current = sessionRef.current;
      if (!current || !current.userId) return;

      const proto = window.location.protocol === 'https:' ? 'wss' : 'ws';
      const fallback = `${proto}://${window.location.hostname || '127.0.0.1'}:9101/ws/chat`;
      let base = current.wsServerUri || import.meta.env.VITE_WS_BASE || fallback;
      base = base.replace(/^http:\/\//, 'ws://').replace(/^https:\/\//, 'wss://');

      let url;
      try {
        url = new URL(base, window.location.href);
      } catch {
        url = new URL(fallback);
      }
      if (!url.searchParams.get('userId')) url.searchParams.set('userId', current.userId);
      if (current.token && !url.searchParams.get('token')) url.searchParams.set('token', current.token);

      setWsStatus('connecting');
      ws = new WebSocket(url.toString());
      wsRef.current = ws;

      ws.onopen = () => {
        if (disposed) return;
        attempts = 0;
        setWsStatus('connected');
        if (pingTimer) clearInterval(pingTimer);
        pingTimer = setInterval(() => {
          if (ws.readyState === WebSocket.OPEN) ws.send('ping');
        }, 25000);
      };
      ws.onmessage = (event) => handleWsMessage(event.data);
      ws.onerror = () => {
        if (!disposed) setWsStatus('error');
      };
      ws.onclose = () => {
        if (pingTimer) {
          clearInterval(pingTimer);
          pingTimer = null;
        }
        if (wsRef.current === ws) wsRef.current = null;
        if (disposed) return;
        setWsStatus('disconnected');
        attempts += 1;
        const delay = Math.min(15000, 1500 * attempts);
        reconnectTimer = setTimeout(connect, delay);
      };
    };

    connect();

    return () => {
      disposed = true;
      if (reconnectTimer) clearTimeout(reconnectTimer);
      if (pingTimer) clearInterval(pingTimer);
      if (ws) {
        ws.onopen = null;
        ws.onmessage = null;
        ws.onerror = null;
        ws.onclose = null;
        ws.close();
      }
      if (wsRef.current === ws) wsRef.current = null;
    };
    // token 刷新不重连，只依赖身份与 WS 地址
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [session?.userId, session?.wsServerUri, handleWsMessage]);

  // ---------------------------------------------------------------- 会话列表 / 打开聊天
  const contacts = useMemo(() => {
    const map = new Map();
    for (const friend of friends) {
      if (!friend.sessionId) continue;
      const sid = String(friend.sessionId);
      map.set(sid, {
        sessionId: sid,
        sessionType: 0,
        peerId: String(friend.userId),
        name: friend.nickname || String(friend.userId),
        avatar: friend.avatar,
        kind: 'friend',
        signature: friend.signature,
        friendStatus: friend.status,
      });
    }
    for (const group of groups) {
      const sid = String(group.sessionId);
      map.set(sid, {
        sessionId: sid,
        sessionType: 1,
        peerId: null,
        name: group.sessionName || `群聊 ${sid}`,
        avatar: group.avatar,
        kind: 'group',
        memberCount: group.memberCount,
        role: group.role,
      });
    }
    for (const item of offline) {
      const sid = String(item.sessionId);
      if (map.has(sid)) continue;
      map.set(sid, {
        sessionId: sid,
        sessionType: Number(item.sessionType) === 1 ? 1 : 0,
        peerId: Number(item.sessionType) === 0 ? String(item.senderId) : null,
        name: item.name || `会话 ${sid}`,
        avatar: item.avatar,
        kind: 'other',
      });
    }
    return Array.from(map.values());
  }, [friends, groups, offline]);

  const chatItems = useMemo(() => {
    const offlineMap = new Map(offline.map((item) => [String(item.sessionId), item]));
    return contacts
      .map((contact) => {
        const off = offlineMap.get(contact.sessionId);
        const lastMsg = lastMessages[contact.sessionId];
        return {
          ...contact,
          lastText: lastMsg ? messagePreview(lastMsg) : off?.lastMsgContent || '',
          lastTime: lastMsg ? lastMsg.createdTime : off?.lastMsgTime || '',
          unread: unreadMap[contact.sessionId] || 0,
        };
      })
      .sort((a, b) => {
        const ta = timeValue(a.lastTime);
        const tb = timeValue(b.lastTime);
        if (ta === tb) return (a.name || '').localeCompare(b.name || '');
        return tb - ta;
      });
  }, [contacts, offline, lastMessages, unreadMap]);

  const openChat = useCallback(
    async (chat) => {
      setSelected(chat);
      setUnreadMap((prev) => ({ ...prev, [chat.sessionId]: 0 }));

      if (!session || historyLoadedRef.current[chat.sessionId]) return;
      historyLoadedRef.current[chat.sessionId] = true;
      try {
        const data = await api('POST', '/offline/messages', {
          token: session.token,
          body: { sessionId: raw(chat.sessionId), unreadOfflineCount: 50 },
        });
        const mapped = mapHistoryItems(Array.isArray(data) ? data : [], chat);
        if (mapped.length > 0) {
          const sorted = sortMessages(mapped);
          setMessagesBySession((prev) => {
            const existing = prev[chat.sessionId] || [];
            const existingSignatures = new Set(existing.map(messageSignature));
            const fresh = sorted.filter((m) => !existingSignatures.has(messageSignature(m)));
            return { ...prev, [chat.sessionId]: sortMessages([...existing, ...fresh]) };
          });
          setLastMessages((prev) => {
            if (prev[chat.sessionId]) return prev;
            return { ...prev, [chat.sessionId]: sorted[sorted.length - 1] };
          });
        }
      } catch {
        // 历史消息接口失败不阻塞当前聊天
      }
    },
    [session],
  );

  const selectedMessages = useMemo(
    () => (selected ? sortMessages(messagesBySession[selected.sessionId] || []) : []),
    [selected, messagesBySession],
  );

  const loadOlder = useCallback(async () => {
    if (!selected || loadingOlder) return;
    const list = sortMessages(messagesBySession[selected.sessionId] || []);
    if (list.length === 0) {
      toast('没有更早的消息了');
      return;
    }
    const time = toBackendTime(list[0].createdTime);
    if (!time) {
      toast('消息时间格式无法识别，暂时不能加载历史', 'error');
      return;
    }
    const current = sessionRef.current;
    if (!current) return;
    setLoadingOlder(true);
    try {
      const data = await api('POST', '/offline/historical/messages', {
        token: current.token,
        body: { sessionId: raw(selected.sessionId), time },
      });
      const mapped = mapHistoryItems(Array.isArray(data) ? data : [], selected);
      if (mapped.length === 0) {
        toast('没有更早的消息了');
        return;
      }
      setMessagesBySession((prev) => {
        const existing = prev[selected.sessionId] || [];
        const sigs = new Set(existing.map(messageSignature));
        const fresh = mapped.filter((m) => !sigs.has(messageSignature(m)));
        if (fresh.length === 0) return prev;
        return { ...prev, [selected.sessionId]: sortMessages([...existing, ...fresh]) };
      });
      toast(`已加载 ${mapped.length} 条更早的消息`, 'ok');
    } catch (err) {
      toast(err.message || '加载历史消息失败', 'error');
    } finally {
      setLoadingOlder(false);
    }
  }, [selected, loadingOlder, messagesBySession, toast]);

  // ---------------------------------------------------------------- 发送消息
  const sendWsMessage = useCallback(
    (type, body) => {
      if (!selected || !session) return false;
      const ws = wsRef.current;
      if (!ws || ws.readyState !== WebSocket.OPEN) {
        toast('WebSocket 未连接，请稍后再试', 'error');
        return false;
      }
      if (selected.sessionType === 0 && !selected.peerId) {
        toast('单聊缺少对方用户 ID', 'error');
        return false;
      }
      const clientMessageId = `c-${Date.now()}-${Math.floor(Math.random() * 100000)}`;
      const payload = {
        sessionId: raw(selected.sessionId),
        sessionType: selected.sessionType,
        senderId: raw(session.userId),
        type,
        body,
        clientMessageId,
      };
      if (selected.sessionType === 0) {
        payload.receiverId = raw(selected.peerId);
      }
      ws.send(encode(payload));

      const optimistic = {
        sessionId: selected.sessionId,
        sessionType: selected.sessionType,
        senderId: session.userId,
        receiverId: selected.sessionType === 0 ? selected.peerId : undefined,
        type,
        body,
        createdTime: new Date().toISOString(),
        messageId: '',
        clientMessageId,
        nickname: session.nickname,
        avatar: session.avatar,
        _localStatus: 'sending',
        _key: clientMessageId,
      };
      setMessagesBySession((prev) => ({
        ...prev,
        [selected.sessionId]: [...(prev[selected.sessionId] || []), optimistic],
      }));
      setLastMessages((prev) => ({ ...prev, [selected.sessionId]: optimistic }));
      return true;
    },
    [selected, session, toast],
  );

  const sendText = useCallback((text) => sendWsMessage(0, { content: text }), [sendWsMessage]);
  const sendEmoji = useCallback((emoji) => sendWsMessage(2, { content: emoji }), [sendWsMessage]);

  const sendImageFile = useCallback(
    async (file) => {
      if (!file || !selected || !session) return;
      if (!file.type.startsWith('image/')) {
        toast('请选择图片文件', 'error');
        return;
      }
      if (file.size > 10 * 1024 * 1024) {
        toast('图片不能超过 10MB', 'error');
        return;
      }
      const target = selected;
      const current = session;
      try {
        const ext = (file.name.match(/\.[a-zA-Z0-9]+$/) || [''])[0].toLowerCase() || '.png';
        const fileName = `chat-images/${current.userId}/${Date.now()}${ext}`;
        const urls = await api('GET', '/user/uploadUrl', {
          token: current.token,
          query: { fileName },
        });
        if (!urls || !urls.uploadUrl || !urls.downloadUrl) throw new Error('获取上传地址失败');
        const putRes = await fetch(urls.uploadUrl, {
          method: 'PUT',
          body: file,
          headers: { 'Content-Type': file.type || 'application/octet-stream' },
        });
        if (!putRes.ok) throw new Error(`上传失败（HTTP ${putRes.status}）`);
        if (!selectedRef.current || String(selectedRef.current.sessionId) !== String(target.sessionId)) {
          toast('会话已切换，图片未发送', 'error');
          return;
        }
        sendWsMessage(1, { content: urls.downloadUrl });
      } catch (err) {
        toast(err.message || '图片发送失败', 'error');
      }
    },
    [selected, session, sendWsMessage, toast],
  );

  // ---------------------------------------------------------------- 申请处理
  const handleApply = useCallback(
    async (apply, status) => {
      if (!session) return;
      try {
        await api('POST', `/contact/${session.userId}/application/${status}`, {
          token: session.token,
          body: { receiveuserIds: [String(apply.userId)] },
        });
        toast(status === 1 ? '已通过好友申请' : '已拒绝好友申请', 'ok');
        await loadContacts(session.token, session.userId);
      } catch (err) {
        toast(err.message || '操作失败', 'error');
      }
    },
    [session, loadContacts, toast],
  );

  // ---------------------------------------------------------------- 群聊事件
  const handleGroupCreated = useCallback(
    async (data) => {
      if (!session) return;
      await loadContacts(session.token, session.userId);
      if (data && data.sessionId) {
        openChat({
          sessionId: String(data.sessionId),
          sessionType: 1,
          peerId: null,
          name: data.sessionName || '新群聊',
          avatar: data.avatar,
          kind: 'group',
          memberCount: data.membersCount,
          role: 0,
        });
      }
    },
    [session, loadContacts, openChat],
  );

  const handleGroupExited = useCallback(
    async (sessionId) => {
      if (!session) return;
      await loadContacts(session.token, session.userId);
      if (selectedRef.current && String(selectedRef.current.sessionId) === String(sessionId)) {
        setSelected(null);
      }
    },
    [session, loadContacts],
  );

  const handleGroupUpdated = useCallback((patch) => {
    if (!patch || !patch.sessionId) return;
    setSelected((prev) =>
      prev && String(prev.sessionId) === String(patch.sessionId) ? { ...prev, ...patch } : prev,
    );
    setModal((prev) =>
      prev && prev.type === 'groupInfo' && String(prev.chat.sessionId) === String(patch.sessionId)
        ? { ...prev, chat: { ...prev.chat, ...patch } }
        : prev,
    );
  }, []);

  const handleAvatarUpdated = useCallback((avatar) => {
    setSession((prev) => {
      if (!prev) return prev;
      const next = { ...prev, avatar };
      saveSession(next);
      return next;
    });
  }, []);

  const handleProfileUpdated = useCallback((patch) => {
    setSession((prev) => {
      if (!prev) return prev;
      const next = { ...prev, ...patch };
      saveSession(next);
      return next;
    });
  }, []);

  const handleOpenFriendChat = useCallback(
    (friend) => {
      if (!friend.sessionId) {
        toast('该好友还没有会话', 'error');
        return;
      }
      openChat({
        sessionId: String(friend.sessionId),
        sessionType: 0,
        peerId: String(friend.userId),
        name: friend.nickname || String(friend.userId),
        avatar: friend.avatar,
        kind: 'friend',
      });
      closeModal();
    },
    [openChat, closeModal, toast],
  );

  const handleFriendRemoved = useCallback((friend) => {
    if (
      selectedRef.current
      && Number(selectedRef.current.sessionType) === 0
      && String(selectedRef.current.peerId) === String(friend.userId)
    ) {
      setSelected(null);
    }
  }, []);

  const handleMemberCount = useCallback((sessionId, memberCount) => {
    setSelected((prev) =>
      prev && String(prev.sessionId) === String(sessionId) ? { ...prev, memberCount } : prev,
    );
  }, []);

  const handleBack = useCallback(() => setSelected(null), []);

  const openModal = useCallback((next) => setModal(next), []);

  if (!session) {
    return <LoginScreen onLogin={handleLogin} />;
  }

  return (
    <div className={`app ${selected ? 'chat-open' : ''}`}>
      <Sidebar
        session={session}
        tab={sidebarTab}
        onTab={setSidebarTab}
        search={search}
        onSearch={setSearch}
        chatItems={chatItems}
        selected={selected}
        onSelectChat={openChat}
        friends={friends}
        groups={groups}
        applies={applies}
        applyUnread={applyUnread}
        notifUnread={notifUnread}
        onAddFriend={() => openModal({ type: 'addFriend' })}
        onCreateGroup={() => openModal({ type: 'createGroup' })}
        onOpenSettings={() => openModal({ type: 'settings' })}
        onOpenNotifications={() => openModal({ type: 'notifications' })}
        onOpenFriendDetail={(friend) => openModal({ type: 'friendDetail', friend })}
        onAcceptApply={(apply) => handleApply(apply, 1)}
        onRejectApply={(apply) => handleApply(apply, 2)}
        wsStatus={wsStatus}
      />

      <main className="chat-pane">
        {selected ? (
          <ChatView
            chat={selected}
            session={session}
            messages={selectedMessages}
            wsStatus={wsStatus}
            loadingOlder={loadingOlder}
            onLoadOlder={loadOlder}
            onSendText={sendText}
            onSendEmoji={sendEmoji}
            onSendImageFile={sendImageFile}
            onOpenGroupInfo={() => openModal({ type: 'groupInfo', chat: selected })}
            onOpenRedPacketSend={() => openModal({ type: 'redPacketSend', chat: selected })}
            onOpenRedPacket={(message) => openModal({ type: 'redPacketOpen', message })}
            onBack={handleBack}
          />
        ) : (
          <EmptyChat hasChats={chatItems.length > 0} />
        )}
      </main>

      {modal?.type === 'addFriend' && (
        <AddFriendModal
          session={session}
          toast={toast}
          onClose={closeModal}
          onSent={() => loadContacts(session.token, session.userId)}
        />
      )}
      {modal?.type === 'createGroup' && (
        <CreateGroupModal
          session={session}
          friends={friends}
          toast={toast}
          onClose={closeModal}
          onCreated={handleGroupCreated}
        />
      )}
      {modal?.type === 'friendDetail' && (
        <FriendDetailModal
          session={session}
          friend={modal.friend}
          toast={toast}
          onClose={closeModal}
          onChanged={() => loadContacts(session.token, session.userId)}
          onOpenChat={handleOpenFriendChat}
          onRemoved={handleFriendRemoved}
        />
      )}
      {modal?.type === 'groupInfo' && (
        <GroupInfoModal
          session={session}
          chat={modal.chat}
          friends={friends}
          toast={toast}
          onClose={closeModal}
          onChanged={() => loadContacts(session.token, session.userId)}
          onGroupUpdated={handleGroupUpdated}
          onMemberCount={(count) => handleMemberCount(modal.chat.sessionId, count)}
          onExited={() => handleGroupExited(modal.chat.sessionId)}
        />
      )}
      {modal?.type === 'settings' && (
        <SettingsModal
          session={session}
          toast={toast}
          onClose={closeModal}
          onLogout={handleLogout}
          onAvatarUpdated={handleAvatarUpdated}
          onProfileUpdated={handleProfileUpdated}
        />
      )}
      {modal?.type === 'notifications' && (
        <NotificationsModal
          session={session}
          toast={toast}
          onClose={closeModal}
          onChanged={refreshCounts}
        />
      )}
      {modal?.type === 'redPacketSend' && (
        <RedPacketSendModal
          session={session}
          chat={modal.chat}
          toast={toast}
          onClose={closeModal}
          onSent={() => loadContacts(session.token, session.userId)}
        />
      )}
      {modal?.type === 'redPacketOpen' && (
        <RedPacketOpenModal
          session={session}
          message={modal.message}
          toast={toast}
          onClose={closeModal}
          onChanged={refreshCounts}
        />
      )}

      <div className="toasts">
        {toasts.map((item) => (
          <div key={item.id} className={`toast ${item.kind}`}>
            {item.text}
          </div>
        ))}
      </div>
    </div>
  );
}
