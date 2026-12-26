import { useEffect, useRef, useState } from 'react';
import {
  X, Search, UserPlus, Users, Check, LogOut, RefreshCw, Gift, Camera, Loader2,
  MessageCircle, Trash2, ShieldOff, ShieldCheck, UserMinus, Crown, Pencil, Save,
  KeyRound, Send, Wallet, ChevronDown, ChevronUp,
} from 'lucide-react';
import Avatar from './Avatar.jsx';
import { api, raw } from '../api.js';
import { formatDateTime, roleLabel } from '../format.js';

export function Modal({ title, onClose, children, wide = false }) {
  useEffect(() => {
    const handler = (e) => {
      if (e.key === 'Escape') onClose();
    };
    window.addEventListener('keydown', handler);
    return () => window.removeEventListener('keydown', handler);
  }, [onClose]);

  return (
    <div
      className="modal-overlay"
      onMouseDown={(e) => {
        if (e.target === e.currentTarget) onClose();
      }}
    >
      <div className={`modal ${wide ? 'wide' : ''}`} role="dialog" aria-modal="true">
        <div className="modal-header">
          <h3>{title}</h3>
          <button className="icon-btn" onClick={onClose} title="关闭">
            <X size={18} />
          </button>
        </div>
        <div className="modal-body">{children}</div>
      </div>
    </div>
  );
}

function genderLabel(value) {
  const n = Number(value);
  if (n === 0) return '女';
  if (n === 1) return '男';
  return '未知';
}

function ErrorLine({ error }) {
  if (!error) return null;
  return <div className="form-error">{error}</div>;
}

// ---------------------------------------------------------------- 添加好友
export function AddFriendModal({ session, toast, onClose, onSent }) {
  const [keyword, setKeyword] = useState('');
  const [result, setResult] = useState(null);
  const [searched, setSearched] = useState(false);
  const [loading, setLoading] = useState(false);
  const [sending, setSending] = useState(false);
  const [error, setError] = useState('');
  const [msg, setMsg] = useState('请求添加好友');
  const [targetId, setTargetId] = useState('');

  const search = async (e) => {
    if (e) e.preventDefault();
    if (!keyword.trim()) {
      setError('请输入关键字');
      return;
    }
    setError('');
    setResult(null);
    setSearched(true);
    setLoading(true);
    try {
      const data = await api('GET', `/contact/${session.userId}/user/search`, {
        token: session.token,
        query: { keyword: keyword.trim() },
      });
      setResult(data || null);
    } catch (err) {
      setError(err.message || '搜索失败');
    } finally {
      setLoading(false);
    }
  };

  const sendRequest = async (target) => {
    if (!target) {
      setError('请输入对方用户 ID');
      return;
    }
    setError('');
    setSending(true);
    try {
      await api('POST', `/contact/${session.userId}/friend/${target}`, {
        token: session.token,
        body: { msg: msg.trim() || '请求添加好友' },
      });
      toast('好友申请已发送', 'ok');
      onSent && onSent();
      onClose();
    } catch (err) {
      setError(err.message || '发送失败');
    } finally {
      setSending(false);
    }
  };

  return (
    <Modal title="添加好友" onClose={onClose}>
      <form className="search-row" onSubmit={search}>
        <div className="input-with-icon">
          <Search size={16} />
          <input
            value={keyword}
            onChange={(e) => setKeyword(e.target.value)}
            placeholder="昵称 / 邮箱 / 手机号"
            autoFocus
          />
        </div>
        <button className="btn primary" type="submit" disabled={loading}>
          {loading ? '搜索中…' : '搜索'}
        </button>
      </form>

      {searched && !loading && !result && !error && (
        <div className="empty-tip">没有找到用户</div>
      )}

      {result && (
        <div className="user-card">
          <Avatar src={result.avatar} name={result.nickname} size={46} />
          <div className="user-card-info">
            <div className="user-card-name">{result.nickname || result.userId}</div>
            <div className="user-card-sub">{result.email || result.phone || result.userId}</div>
            {result.signature && <div className="user-card-sub">{result.signature}</div>}
          </div>
          <button className="btn primary small" disabled={sending} onClick={() => sendRequest(result.userId)}>
            加好友
          </button>
        </div>
      )}

      <div className="field-label">申请消息</div>
      <input className="full-input" value={msg} onChange={(e) => setMsg(e.target.value)} placeholder="请求添加好友" />

      <div className="field-label">或直接填写对方用户 ID</div>
      <div className="inline-row">
        <input
          className="full-input"
          value={targetId}
          onChange={(e) => setTargetId(e.target.value)}
          placeholder="对方用户 ID"
        />
        <button className="btn primary" disabled={sending} onClick={() => sendRequest(targetId.trim())}>
          <UserPlus size={15} /> 发送申请
        </button>
      </div>

      <ErrorLine error={error} />
    </Modal>
  );
}

// ---------------------------------------------------------------- 创建群聊
export function CreateGroupModal({ session, friends, toast, onClose, onCreated }) {
  const [selectedIds, setSelectedIds] = useState(() => new Set());
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');

  const toggle = (id) => {
    setSelectedIds((prev) => {
      const next = new Set(prev);
      if (next.has(id)) next.delete(id);
      else next.add(id);
      return next;
    });
  };

  const submit = async () => {
    if (selectedIds.size === 0) {
      setError('请至少选择一位好友');
      return;
    }
    setError('');
    setLoading(true);
    try {
      const data = await api('POST', '/group/', {
        token: session.token,
        body: {
          creatorId: raw(session.userId),
          memberIds: Array.from(selectedIds).map((id) => raw(id)),
        },
      });
      toast('群聊已创建', 'ok');
      onCreated(data);
      onClose();
    } catch (err) {
      setError(err.message || '创建失败');
    } finally {
      setLoading(false);
    }
  };

  return (
    <Modal title="创建群聊" onClose={onClose}>
      {friends.length === 0 ? (
        <div className="empty-tip">还没有好友，先添加好友再建群吧</div>
      ) : (
        <div className="check-list">
          {friends.map((friend) => {
            const id = String(friend.userId);
            return (
              <label key={id} className="check-row">
                <input
                  type="checkbox"
                  checked={selectedIds.has(id)}
                  onChange={() => toggle(id)}
                />
                <Avatar src={friend.avatar} name={friend.nickname} size={38} />
                <div className="check-row-text">
                  <div className="check-row-name">{friend.nickname || id}</div>
                  <div className="check-row-sub">{id}</div>
                </div>
              </label>
            );
          })}
        </div>
      )}
      <ErrorLine error={error} />
      <div className="modal-footer">
        <button className="btn ghost" onClick={onClose}>取消</button>
        <button className="btn primary" onClick={submit} disabled={loading}>
          <Users size={15} /> {loading ? '创建中…' : `创建群聊 (${selectedIds.size})`}
        </button>
      </div>
    </Modal>
  );
}

// ---------------------------------------------------------------- 好友资料
export function FriendDetailModal({ session, friend, toast, onClose, onChanged, onOpenChat, onRemoved }) {
  const [detail, setDetail] = useState(null);
  const [loading, setLoading] = useState(true);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');

  const load = async () => {
    try {
      const data = await api('GET', `/contact/${session.userId}/friend/${friend.userId}`, {
        token: session.token,
      });
      setDetail(data || null);
    } catch (err) {
      setError(err.message || '加载好友资料失败');
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    load();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [friend.userId]);

  const blocked = Number(detail?.status) === 1;

  const toggleBlock = async () => {
    if (!window.confirm(blocked ? '确定解除拉黑该好友吗？' : '确定拉黑该好友吗？')) return;
    setBusy(true);
    setError('');
    try {
      if (blocked) {
        await api('DELETE', `/contact/${session.userId}/block/${friend.userId}`, { token: session.token });
      } else {
        await api('POST', `/contact/${session.userId}/block/${friend.userId}`, { token: session.token });
      }
      toast(blocked ? '已解除拉黑' : '已拉黑', 'ok');
      await load();
      onChanged && onChanged();
    } catch (err) {
      setError(err.message || '操作失败');
    } finally {
      setBusy(false);
    }
  };

  const removeFriend = async () => {
    if (!window.confirm('删除好友后会话也将删除，确定吗？')) return;
    setBusy(true);
    setError('');
    try {
      await api('DELETE', `/contact/${session.userId}/friend/${friend.userId}`, { token: session.token });
      toast('已删除好友', 'ok');
      onRemoved && onRemoved(friend);
      onChanged && onChanged();
      onClose();
    } catch (err) {
      setError(err.message || '删除好友失败');
    } finally {
      setBusy(false);
    }
  };

  const avatar = detail?.avatar || friend.avatar;
  const name = detail?.nickname || friend.nickname || friend.userId;

  return (
    <Modal title="好友资料" onClose={onClose}>
      {loading ? (
        <div className="empty-tip">加载中…</div>
      ) : (
        <>
          <div className="profile-head">
            <Avatar src={avatar} name={name} size={76} />
            <div className="profile-name">{name}</div>
            {blocked && <span className="tag danger">已拉黑</span>}
          </div>
          <div className="profile-rows">
            <div className="profile-row"><span>用户 ID</span><code>{friend.userId}</code></div>
            <div className="profile-row"><span>昵称</span><span>{detail?.nickname || '-'}</span></div>
            <div className="profile-row"><span>邮箱</span><span>{detail?.email || '-'}</span></div>
            <div className="profile-row"><span>手机号</span><span>{detail?.phone || '-'}</span></div>
            <div className="profile-row"><span>个性签名</span><span>{detail?.signature || '-'}</span></div>
            <div className="profile-row"><span>性别</span><span>{genderLabel(detail?.gender)}</span></div>
          </div>
        </>
      )}
      <ErrorLine error={error} />
      <div className="modal-footer">
        <button className="btn ghost" onClick={onClose}>关闭</button>
        <button className="btn" onClick={() => onOpenChat && onOpenChat(friend)} disabled={busy}>
          <MessageCircle size={15} /> 发消息
        </button>
        <button className={`btn ${blocked ? '' : 'danger'}`} onClick={toggleBlock} disabled={busy}>
          {blocked ? <><ShieldCheck size={15} /> 解除拉黑</> : <><ShieldOff size={15} /> 拉黑</>}
        </button>
        <button className="btn danger" onClick={removeFriend} disabled={busy}>
          <Trash2 size={15} /> 删除好友
        </button>
      </div>
    </Modal>
  );
}

// ---------------------------------------------------------------- 群信息
export function GroupInfoModal({
  session, chat, friends = [], toast, onClose, onChanged, onGroupUpdated, onMemberCount, onExited,
}) {
  const [members, setMembers] = useState([]);
  const [total, setTotal] = useState(0);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [busy, setBusy] = useState('');
  const [name, setName] = useState(chat.name || '');
  const [showRename, setShowRename] = useState(false);
  const [showInvite, setShowInvite] = useState(false);
  const [inviteIds, setInviteIds] = useState(() => new Set());
  const [transferId, setTransferId] = useState('');
  const fileRef = useRef(null);

  const loadMembers = async (silent = false) => {
    if (!silent) setLoading(true);
    try {
      const data = await api('GET', `/group/${chat.sessionId}/members`, {
        token: session.token,
        query: { pageNum: 1, pageSize: 100 },
      });
      const list = data && Array.isArray(data.list) ? data.list : [];
      setMembers(list);
      const count = data && data.total !== undefined ? data.total : list.length;
      setTotal(count);
      onMemberCount && onMemberCount(count);
    } catch (err) {
      setError(err.message || '加载群成员失败');
    } finally {
      if (!silent) setLoading(false);
    }
  };

  useEffect(() => {
    loadMembers();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [chat.sessionId]);

  const me = members.find((m) => String(m.userId) === String(session.userId));
  const myRole = me ? Number(me.role) : Number(chat.role ?? 2);
  const isOwner = myRole === 0;
  const isAdmin = myRole === 1;
  const canManage = isOwner || isAdmin;

  const memberIds = new Set(members.map((m) => String(m.userId)));
  const inviteCandidates = friends.filter((f) => !memberIds.has(String(f.userId)));
  const transferCandidates = members.filter((m) => String(m.userId) !== String(session.userId));

  const canKick = (member) => {
    if (String(member.userId) === String(session.userId)) return false;
    if (Number(member.role) === 0) return false;
    if (isOwner) return true;
    return isAdmin && Number(member.role) === 2;
  };

  const afterChange = async () => {
    await loadMembers(true);
    onChanged && onChanged();
  };

  const toggleInvite = (id) => {
    setInviteIds((prev) => {
      const next = new Set(prev);
      if (next.has(id)) next.delete(id);
      else next.add(id);
      return next;
    });
  };

  const invite = async () => {
    if (inviteIds.size === 0) {
      setError('请选择要邀请的好友');
      return;
    }
    setBusy('invite');
    setError('');
    try {
      const data = await api('POST', '/group/invite', {
        token: session.token,
        body: {
          sessionId: raw(chat.sessionId),
          inviterId: raw(session.userId),
          inviteeIds: Array.from(inviteIds).map((id) => raw(id)),
        },
      });
      const success = data?.successIds?.length || 0;
      const failed = data?.failedIds?.length || 0;
      toast(`邀请成功 ${success} 人${failed ? `，${failed} 人失败` : ''}`, 'ok');
      setInviteIds(new Set());
      await afterChange();
    } catch (err) {
      setError(err.message || '邀请失败');
    } finally {
      setBusy('');
    }
  };

  const kick = async (member) => {
    const label = member.nickname || member.userId;
    if (!window.confirm(`确定将 ${label} 移出群聊吗？`)) return;
    setBusy(`kick-${member.userId}`);
    setError('');
    try {
      const data = await api('POST', '/group/kick', {
        token: session.token,
        body: {
          sessionId: String(chat.sessionId),
          operatorId: raw(session.userId),
          memberIds: [raw(member.userId)],
        },
      });
      if (data?.successIds?.length) {
        toast('已移出群聊', 'ok');
        await afterChange();
      } else {
        toast('没有权限或操作失败', 'error');
      }
    } catch (err) {
      setError(err.message || '移除成员失败');
    } finally {
      setBusy('');
    }
  };

  const saveName = async () => {
    const nextName = name.trim();
    if (!nextName) {
      setError('群名称不能为空');
      return;
    }
    setBusy('rename');
    setError('');
    try {
      await api('POST', '/group/update', {
        token: session.token,
        body: { sessionId: raw(chat.sessionId), operatorId: raw(session.userId), name: nextName },
      });
      toast('群名称已更新', 'ok');
      onGroupUpdated && onGroupUpdated({ sessionId: String(chat.sessionId), name: nextName });
      setShowRename(false);
      onChanged && onChanged();
    } catch (err) {
      setError(err.message || '修改群名称失败');
    } finally {
      setBusy('');
    }
  };

  const changeGroupAvatar = async (event) => {
    const file = event.target.files && event.target.files[0];
    event.target.value = '';
    if (!file) return;
    if (!file.type.startsWith('image/')) {
      setError('请选择图片文件');
      return;
    }
    if (file.size > 5 * 1024 * 1024) {
      setError('图片不能超过 5MB');
      return;
    }
    setBusy('avatar');
    setError('');
    try {
      const ext = (file.name.match(/\.[a-zA-Z0-9]+$/) || [''])[0].toLowerCase() || '.png';
      const fileName = `group-avatars/${chat.sessionId}/${Date.now()}${ext}`;
      const urls = await api('GET', '/user/uploadUrl', {
        token: session.token,
        query: { fileName },
      });
      if (!urls || !urls.uploadUrl || !urls.downloadUrl) throw new Error('获取上传地址失败');
      const putRes = await fetch(urls.uploadUrl, {
        method: 'PUT',
        body: file,
        headers: { 'Content-Type': file.type || 'application/octet-stream' },
      });
      if (!putRes.ok) throw new Error(`上传失败（HTTP ${putRes.status}）`);
      await api('POST', '/group/update', {
        token: session.token,
        body: {
          sessionId: raw(chat.sessionId),
          operatorId: raw(session.userId),
          avatar: urls.downloadUrl,
        },
      });
      toast('群头像已更新', 'ok');
      onGroupUpdated && onGroupUpdated({ sessionId: String(chat.sessionId), avatar: urls.downloadUrl });
      onChanged && onChanged();
    } catch (err) {
      setError(err.message || '修改群头像失败');
    } finally {
      setBusy('');
    }
  };

  const transfer = async () => {
    if (!transferId) {
      setError('请选择新的群主');
      return;
    }
    if (!window.confirm('确定转让群主吗？转让后你将成为管理员。')) return;
    setBusy('transfer');
    setError('');
    try {
      await api('POST', '/group/transfer', {
        token: session.token,
        body: {
          sessionId: raw(chat.sessionId),
          ownerId: raw(session.userId),
          newOwnerId: raw(transferId),
        },
      });
      toast('群主已转让', 'ok');
      setTransferId('');
      await afterChange();
    } catch (err) {
      setError(err.message || '转让失败');
    } finally {
      setBusy('');
    }
  };

  const dissolve = async () => {
    if (!window.confirm('解散后所有成员将无法再进入该群聊，确定解散吗？')) return;
    setBusy('dissolve');
    setError('');
    try {
      await api('POST', '/group/dissolve', {
        token: session.token,
        body: { sessionId: raw(chat.sessionId), ownerId: raw(session.userId) },
      });
      toast('群聊已解散', 'ok');
      onExited && onExited();
      onChanged && onChanged();
      onClose();
    } catch (err) {
      setError(err.message || '解散失败');
    } finally {
      setBusy('');
    }
  };

  const exitGroup = async () => {
    if (isOwner) {
      setError('群主不能直接退出，请先转让群主或解散群聊');
      return;
    }
    if (!window.confirm('确定退出该群聊吗？')) return;
    setBusy('exit');
    setError('');
    try {
      await api('POST', '/group/exit', {
        token: session.token,
        body: { sessionId: raw(chat.sessionId), userId: raw(session.userId) },
      });
      toast('已退出群聊', 'ok');
      onExited && onExited();
      onClose();
    } catch (err) {
      setError(err.message || '退出失败');
    } finally {
      setBusy('');
    }
  };

  return (
    <Modal title={chat.name || '群聊信息'} onClose={onClose} wide>
      <div className="group-summary">
        <Avatar src={chat.avatar} name={chat.name} size={56} />
        <div style={{ flex: 1 }}>
          <div className="group-summary-name">{chat.name}</div>
          <div className="group-summary-sub">
            {total !== null ? `${total} 位成员` : '加载中…'} · 我的身份：{roleLabel(myRole)}
          </div>
        </div>
        {canManage && (
          <button className="btn small subtle" onClick={() => setShowRename((v) => !v)}>
            <Pencil size={14} /> 编辑群资料
          </button>
        )}
      </div>

      {showRename && canManage && (
        <div className="panel-box">
          <label className="field-label">群名称</label>
          <div className="inline-row">
            <input
              className="full-input"
              value={name}
              maxLength={64}
              onChange={(e) => setName(e.target.value)}
              placeholder="群名称"
            />
            <button className="btn primary" onClick={saveName} disabled={busy !== ''}>
              <Save size={15} /> 保存
            </button>
          </div>
          <div className="field-label">群头像</div>
          <button className="btn subtle" onClick={() => fileRef.current && fileRef.current.click()} disabled={busy !== ''}>
            {busy === 'avatar' ? '上传中…' : '更换群头像'}
          </button>
          <input ref={fileRef} type="file" accept="image/*" className="hidden-file" onChange={changeGroupAvatar} />
        </div>
      )}

      <div className="field-label">群成员</div>
      {loading ? (
        <div className="empty-tip">加载中…</div>
      ) : members.length === 0 ? (
        <div className="empty-tip">暂无成员</div>
      ) : (
        <div className="member-list">
          {members.map((member) => (
            <div key={member.userId} className="member-row">
              <Avatar src={member.avatar} name={member.nickname} size={36} />
              <div className="member-row-name">{member.nickname || member.userId}</div>
              <span className={`role-tag role-${member.role}`}>{roleLabel(member.role)}</span>
              {canKick(member) && (
                <button
                  type="button"
                  className="icon-btn member-kick"
                  title="移出群聊"
                  disabled={busy !== ''}
                  onClick={() => kick(member)}
                >
                  <UserMinus size={16} />
                </button>
              )}
            </div>
          ))}
        </div>
      )}

      {canManage && (
        <>
          <div className="field-label">邀请好友入群</div>
          {inviteCandidates.length === 0 ? (
            <div className="empty-tip">没有可邀请的好友</div>
          ) : (
            <>
              <button className="btn subtle" onClick={() => setShowInvite((v) => !v)}>
                <UserPlus size={15} /> {showInvite ? '收起好友列表' : '选择好友邀请入群'}
              </button>
              {showInvite && (
                <div className="check-list">
                  {inviteCandidates.map((friend) => {
                    const id = String(friend.userId);
                    return (
                      <label key={id} className="check-row">
                        <input
                          type="checkbox"
                          checked={inviteIds.has(id)}
                          onChange={() => toggleInvite(id)}
                        />
                        <Avatar src={friend.avatar} name={friend.nickname} size={36} />
                        <div className="check-row-text">
                          <div className="check-row-name">{friend.nickname || id}</div>
                          <div className="check-row-sub">{id}</div>
                        </div>
                      </label>
                    );
                  })}
                </div>
              )}
              {inviteIds.size > 0 && (
                <button className="btn primary" onClick={invite} disabled={busy !== ''}>
                  <UserPlus size={15} /> {busy === 'invite' ? '邀请中…' : `邀请 (${inviteIds.size})`}
                </button>
              )}
            </>
          )}
        </>
      )}

      {isOwner && transferCandidates.length > 0 && (
        <>
          <div className="field-label">转让群主</div>
          <div className="inline-row">
            <select
              className="full-input"
              value={transferId}
              onChange={(e) => setTransferId(e.target.value)}
            >
              <option value="">选择新群主</option>
              {transferCandidates.map((member) => (
                <option key={member.userId} value={String(member.userId)}>
                  {member.nickname || member.userId}（{roleLabel(member.role)}）
                </option>
              ))}
            </select>
            <button className="btn" onClick={transfer} disabled={busy !== '' || !transferId}>
              <Crown size={15} /> 转让
            </button>
          </div>
        </>
      )}

      <ErrorLine error={error} />
      <div className="modal-footer">
        <button className="btn ghost" onClick={onClose}>关闭</button>
        {isOwner ? (
          <button className="btn danger" onClick={dissolve} disabled={busy !== ''}>
            <Trash2 size={15} /> {busy === 'dissolve' ? '解散中…' : '解散群聊'}
          </button>
        ) : (
          <button className="btn danger" onClick={exitGroup} disabled={busy !== ''}>
            {busy === 'exit' ? '退出中…' : '退出群聊'}
          </button>
        )}
      </div>
    </Modal>
  );
}

// ---------------------------------------------------------------- 个人资料 / 设置
export function SettingsModal({
  session, toast, onClose, onLogout, onAvatarUpdated, onProfileUpdated,
}) {
  const [info, setInfo] = useState(null);
  const [balance, setBalance] = useState(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [loggingOut, setLoggingOut] = useState(false);
  const [uploading, setUploading] = useState(false);
  const fileRef = useRef(null);

  const [nickname, setNickname] = useState(session.nickname || '');
  const [description, setDescription] = useState(session.description || '');
  const [gender, setGender] = useState(String(session.gender ?? 2));
  const [savingProfile, setSavingProfile] = useState(false);

  const [code, setCode] = useState('');
  const [newPassword, setNewPassword] = useState('');
  const [confirmPassword, setConfirmPassword] = useState('');
  const [sendingCode, setSendingCode] = useState(false);
  const [countdown, setCountdown] = useState(0);
  const [changingPassword, setChangingPassword] = useState(false);

  const [showBalanceLogs, setShowBalanceLogs] = useState(false);
  const [balanceLogs, setBalanceLogs] = useState([]);
  const [logsLoading, setLogsLoading] = useState(false);

  const load = async () => {
    setLoading(true);
    setError('');
    const [infoRes, balanceRes] = await Promise.allSettled([
      api('GET', '/user/getUserInfo', { token: session.token, query: { userId: session.userId } }),
      api('GET', `/user/balance/${session.userId}`, { token: session.token }),
    ]);
    if (infoRes.status === 'fulfilled') {
      setInfo(infoRes.value);
      setNickname(infoRes.value?.nickname || session.nickname || '');
      setDescription(infoRes.value?.description || '');
      setGender(String(infoRes.value?.gender ?? 2));
    }
    if (balanceRes.status === 'fulfilled') setBalance(balanceRes.value);
    if (infoRes.status === 'rejected' && balanceRes.status === 'rejected') {
      setError(infoRes.reason?.message || '加载失败');
    }
    setLoading(false);
  };

  useEffect(() => {
    load();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  useEffect(() => {
    if (countdown <= 0) return undefined;
    const timer = setInterval(() => setCountdown((value) => Math.max(0, value - 1)), 1000);
    return () => clearInterval(timer);
  }, [countdown]);

  const logout = async () => {
    if (!window.confirm('确定退出当前账号吗？')) return;
    setLoggingOut(true);
    try {
      await onLogout();
      onClose();
    } finally {
      setLoggingOut(false);
    }
  };

  const changeAvatar = async (event) => {
    const file = event.target.files && event.target.files[0];
    event.target.value = '';
    if (!file) return;
    if (!file.type.startsWith('image/')) {
      setError('请选择图片文件');
      return;
    }
    if (file.size > 5 * 1024 * 1024) {
      setError('图片不能超过 5MB');
      return;
    }
    setError('');
    setUploading(true);
    try {
      const ext = (file.name.match(/\.[a-zA-Z0-9]+$/) || [''])[0].toLowerCase() || '.png';
      const fileName = `avatars/${session.userId}/${Date.now()}${ext}`;
      const urls = await api('GET', '/user/uploadUrl', {
        token: session.token,
        query: { fileName },
      });
      if (!urls || !urls.uploadUrl || !urls.downloadUrl) throw new Error('获取上传地址失败');
      const putRes = await fetch(urls.uploadUrl, {
        method: 'PUT',
        body: file,
        headers: { 'Content-Type': file.type || 'application/octet-stream' },
      });
      if (!putRes.ok) throw new Error(`上传失败（HTTP ${putRes.status}）`);
      await api('POST', '/user/update/avatar', {
        token: session.token,
        body: { uri: urls.downloadUrl, userId: raw(session.userId) },
      });
      setInfo((prev) => ({ ...(prev || {}), avatar: urls.downloadUrl }));
      onAvatarUpdated && onAvatarUpdated(urls.downloadUrl);
      toast('头像已更新', 'ok');
    } catch (err) {
      setError(err.message || '头像更新失败');
    } finally {
      setUploading(false);
    }
  };

  const saveProfile = async () => {
    const nextNickname = nickname.trim();
    if (!nextNickname) {
      setError('昵称不能为空');
      return;
    }
    setError('');
    setSavingProfile(true);
    try {
      const payload = {
        userId: raw(session.userId),
        nickname: nextNickname,
        description: description.trim(),
        gender: Number(gender),
      };
      await api('POST', '/user/update/profile', { token: session.token, body: payload });
      const patch = { nickname: nextNickname, description: description.trim(), gender: Number(gender) };
      setInfo((prev) => ({ ...(prev || {}), ...patch }));
      onProfileUpdated && onProfileUpdated(patch);
      toast('个人资料已更新', 'ok');
    } catch (err) {
      setError(err.message || '保存资料失败');
    } finally {
      setSavingProfile(false);
    }
  };

  const sendPasswordCode = async () => {
    if (countdown > 0 || sendingCode) return;
    setError('');
    setSendingCode(true);
    try {
      const data = await api('GET', '/user/sendCaptcha', {
        token: session.token,
        query: { account },
      });
      toast(typeof data === 'string' && data ? data : '验证码已发送', 'ok');
      setCountdown(60);
    } catch (err) {
      setError(err.message || '发送验证码失败');
    } finally {
      setSendingCode(false);
    }
  };

  const changePassword = async () => {
    const pwd = newPassword.trim();
    if (!code.trim()) {
      setError('请填写验证码');
      return;
    }
    if (!pwd) {
      setError('请填写新密码');
      return;
    }
    if (pwd.length < 6) {
      setError('密码长度不能少于 6 位');
      return;
    }
    if (pwd !== confirmPassword) {
      setError('两次输入的密码不一致');
      return;
    }
    setError('');
    setChangingPassword(true);
    try {
      const data = await api('POST', '/user/updatePassword', {
        token: session.token,
        body: {
          account,
          password: pwd,
          confirmPassword,
          code: code.trim(),
        },
      });
      toast(typeof data === 'string' && data ? data : '密码修改成功', 'ok');
      setCode('');
      setNewPassword('');
      setConfirmPassword('');
    } catch (err) {
      setError(err.message || '修改密码失败');
    } finally {
      setChangingPassword(false);
    }
  };

  const toggleBalanceLogs = async () => {
    const next = !showBalanceLogs;
    setShowBalanceLogs(next);
    if (!next) return;
    setError('');
    setLogsLoading(true);
    try {
      const data = await api('GET', `/user/balanceDetail/${session.userId}`, {
        token: session.token,
        query: { pageNum: 1, pageSize: 20 },
      });
      setBalanceLogs(data && Array.isArray(data.list) ? data.list : []);
    } catch (err) {
      setError(err.message || '加载余额明细失败');
    } finally {
      setLogsLoading(false);
    }
  };

  const nicknameShown = info?.nickname || session.nickname;
  const account = info?.account || session.account;
  const avatar = info?.avatar || session.avatar;

  const logTypeLabel = (type) => {
    switch (Number(type)) {
      case 0: return '红包支出';
      case 1: return '红包收入';
      case 2: return '红包退回';
      default: return '变动';
    }
  };

  return (
    <Modal title="个人资料与设置" onClose={onClose} wide>
      <div className="profile-head">
        <div className="profile-avatar-wrap">
          <Avatar src={avatar} name={nicknameShown} size={76} />
          <button
            type="button"
            className="avatar-edit-btn"
            title="更换头像"
            onClick={() => fileRef.current && fileRef.current.click()}
            disabled={uploading}
          >
            {uploading ? <Loader2 size={15} className="spin" /> : <Camera size={15} />}
          </button>
          <input ref={fileRef} type="file" accept="image/*" className="hidden-file" onChange={changeAvatar} />
        </div>
        <div className="profile-name">{nicknameShown || '未设置昵称'}</div>
        <div className="profile-account">{account || ''}</div>
        <button
          type="button"
          className="btn small subtle"
          onClick={() => fileRef.current && fileRef.current.click()}
          disabled={uploading}
        >
          {uploading ? '上传中…' : '更换头像'}
        </button>
      </div>

      <div className="profile-rows">
        <div className="profile-row"><span>用户 ID</span><code>{session.userId}</code></div>
        <div className="profile-row"><span>账号</span><span>{account || '-'}</span></div>
        <div className="profile-row">
          <span>余额</span>
          <span>
            {balance ? `${balance.balance} 元` : loading ? '加载中…' : '-'}
            <button type="button" className="link-btn" onClick={toggleBalanceLogs}>
              {showBalanceLogs ? '收起明细' : '查看明细'}
            </button>
          </span>
        </div>
      </div>

      {showBalanceLogs && (
        <div className="balance-logs">
          {logsLoading ? (
            <div className="empty-tip">加载中…</div>
          ) : balanceLogs.length === 0 ? (
            <div className="empty-tip">暂无余额明细</div>
          ) : (
            balanceLogs.map((item, index) => (
              <div key={`${item.time}-${index}`} className="balance-log-row">
                <div>
                  <div className="balance-log-type">{logTypeLabel(item.type)}</div>
                  <div className="balance-log-time">{item.time}</div>
                </div>
                <div className={`balance-log-amount ${Number(item.amount) < 0 ? 'minus' : 'plus'}`}>
                  {Number(item.amount) > 0 ? '+' : ''}{item.amount} 元
                </div>
              </div>
            ))
          )}
        </div>
      )}

      <div className="panel-box">
        <div className="panel-title">编辑资料</div>
        <label className="field-label">昵称</label>
        <input
          className="full-input"
          value={nickname}
          maxLength={32}
          onChange={(e) => setNickname(e.target.value)}
          placeholder="昵称"
        />
        <label className="field-label">个性签名</label>
        <input
          className="full-input"
          value={description}
          maxLength={128}
          onChange={(e) => setDescription(e.target.value)}
          placeholder="写一句个性签名"
        />
        <label className="field-label">性别</label>
        <select className="full-input" value={gender} onChange={(e) => setGender(e.target.value)}>
          <option value="0">女</option>
          <option value="1">男</option>
          <option value="2">未知</option>
        </select>
        <div className="panel-actions">
          <button className="btn primary" onClick={saveProfile} disabled={savingProfile}>
            <Save size={15} /> {savingProfile ? '保存中…' : '保存资料'}
          </button>
        </div>
      </div>

      <div className="panel-box">
        <div className="panel-title"><KeyRound size={15} /> 修改密码</div>
        <div className="field-label">验证码将发送到：{account || '当前账号'}</div>
        <div className="inline-row">
          <input
            className="full-input"
            value={code}
            onChange={(e) => setCode(e.target.value)}
            placeholder="验证码"
            inputMode="numeric"
          />
          <button className="btn subtle" onClick={sendPasswordCode} disabled={sendingCode || countdown > 0}>
            <Send size={14} /> {countdown > 0 ? `${countdown}s` : sendingCode ? '发送中…' : '发送验证码'}
          </button>
        </div>
        <label className="field-label">新密码</label>
        <input
          className="full-input"
          type="password"
          value={newPassword}
          onChange={(e) => setNewPassword(e.target.value)}
          placeholder="至少 6 位"
        />
        <label className="field-label">确认新密码</label>
        <input
          className="full-input"
          type="password"
          value={confirmPassword}
          onChange={(e) => setConfirmPassword(e.target.value)}
          placeholder="再次输入新密码"
        />
        <div className="panel-actions">
          <button className="btn primary" onClick={changePassword} disabled={changingPassword}>
            <KeyRound size={15} /> {changingPassword ? '修改中…' : '修改密码'}
          </button>
        </div>
      </div>

      <ErrorLine error={error} />
      <div className="modal-footer">
        <button className="btn ghost" onClick={load} disabled={loading}>
          <RefreshCw size={15} /> 刷新
        </button>
        <button className="btn danger" onClick={logout} disabled={loggingOut}>
          <LogOut size={15} /> {loggingOut ? '退出中…' : '退出登录'}
        </button>
      </div>
    </Modal>
  );
}

// ---------------------------------------------------------------- 系统通知
export function describeNotification(content) {
  if (!content) return '系统通知';
  try {
    const data = typeof content === 'string' ? JSON.parse(content) : content;
    const body = data.body || {};
    if (data.type === 101) return `好友申请：${body.nickname || ''} — ${body.msg || ''}`;
    if (data.type === 102) return `新会话：${body.sessionName || ''}`;
    if (data.type === 103) return `你加入了群聊：${body.sessionName || ''}`;
    if (data.type === 104) return `你已被移出群聊`;
    return content;
  } catch {
    return content;
  }
}

export function NotificationsModal({ session, toast, onClose, onChanged }) {
  const [items, setItems] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [busyId, setBusyId] = useState(null);

  const load = async () => {
    setError('');
    try {
      const data = await api('GET', `/offline/notification/${session.userId}/unread`, {
        token: session.token,
        query: { pageNum: 1, pageSize: 50 },
      });
      setItems(data && Array.isArray(data.list) ? data.list : []);
    } catch (err) {
      setError(err.message || '加载失败');
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    load();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  const markRead = async (id) => {
    setBusyId(id);
    try {
      await api('POST', `/offline/notification/${session.userId}/read/${id}`, { token: session.token });
      toast('已标记为已读', 'ok');
      await load();
      onChanged && onChanged();
    } catch (err) {
      toast(err.message || '操作失败', 'error');
    } finally {
      setBusyId(null);
    }
  };

  const markAll = async () => {
    try {
      await api('POST', `/offline/notification/${session.userId}/read/all`, { token: session.token });
      toast('全部标为已读', 'ok');
      await load();
      onChanged && onChanged();
    } catch (err) {
      toast(err.message || '操作失败', 'error');
    }
  };

  return (
    <Modal title="系统通知" onClose={onClose} wide>
      {loading ? (
        <div className="empty-tip">加载中…</div>
      ) : items.length === 0 ? (
        <div className="empty-tip">暂无未读通知</div>
      ) : (
        <div className="notify-list">
          {items.map((item) => (
            <div key={String(item.id)} className="notify-row">
              <div className="notify-content">
                <div className="notify-text">{describeNotification(item.content)}</div>
                <div className="notify-time">{formatDateTime(item.createdTime)}</div>
              </div>
              <button
                className="btn small"
                disabled={busyId === item.id}
                onClick={() => markRead(item.id)}
              >
                <Check size={14} /> 已读
              </button>
            </div>
          ))}
        </div>
      )}

      <ErrorLine error={error} />
      <div className="modal-footer">
        <button className="btn ghost" onClick={onClose}>关闭</button>
        <button className="btn primary" onClick={markAll} disabled={items.length === 0}>
          全部标为已读
        </button>
      </div>
    </Modal>
  );
}

// ---------------------------------------------------------------- 发红包
export function RedPacketSendModal({ session, chat, toast, onClose, onSent }) {
  const [wrapper, setWrapper] = useState('恭喜发财，大吉大利');
  const [type, setType] = useState('1');
  const [amount, setAmount] = useState('');
  const [count, setCount] = useState(chat.sessionType === 1 ? '5' : '1');
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');

  const send = async () => {
    const total = amount.trim();
    if (!total || Number.isNaN(Number(total)) || Number(total) <= 0) {
      setError('请输入正确的金额（元）');
      return;
    }
    const totalCount = Number(count);
    if (!Number.isInteger(totalCount) || totalCount <= 0) {
      setError('请输入正确的红包个数');
      return;
    }
    if (chat.sessionType === 0 && !chat.peerId) {
      setError('单聊缺少对方用户 ID');
      return;
    }
    setError('');
    setLoading(true);
    try {
      // 红包服务的 sessionType 已与 realtime 对齐：0=单聊，1=群聊
      const rpSessionType = chat.sessionType;
      const body = {
        senderId: raw(session.userId),
        sessionId: raw(chat.sessionId),
        sessionType: rpSessionType,
        type: 3,
        clientMessageId: `rp-${Date.now()}`,
        body: {
          redPacketType: Number(type),
          totalAmount: total,
          totalCount,
          redPacketWrapperText: wrapper.trim() || '恭喜发财',
        },
      };
      if (chat.sessionType === 0) body.receiverId = raw(chat.peerId);
      await api('POST', '/chat/redPacket/send', { token: session.token, body });
      toast('红包已发出', 'ok');
      onSent && onSent();
      onClose();
    } catch (err) {
      setError(err.message || '发送失败');
    } finally {
      setLoading(false);
    }
  };

  return (
    <Modal title="发红包" onClose={onClose}>
      <div className="rp-form">
        <label className="field-label">红包类型</label>
        <div className="segmented">
          <button type="button" className={type === '0' ? 'active' : ''} onClick={() => setType('0')}>普通红包</button>
          <button type="button" className={type === '1' ? 'active' : ''} onClick={() => setType('1')}>随机红包</button>
        </div>

        <label className="field-label">总金额（元）</label>
        <input className="full-input" value={amount} onChange={(e) => setAmount(e.target.value)} placeholder="例如 10.00" inputMode="decimal" />

        <label className="field-label">红包个数</label>
        <input className="full-input" value={count} onChange={(e) => setCount(e.target.value)} placeholder="1" inputMode="numeric" />

        <label className="field-label">祝福语</label>
        <input className="full-input" value={wrapper} onChange={(e) => setWrapper(e.target.value)} placeholder="恭喜发财，大吉大利" />
      </div>
      <ErrorLine error={error} />
      <div className="modal-footer">
        <button className="btn ghost" onClick={onClose}>取消</button>
        <button className="btn primary" onClick={send} disabled={loading}>
          <Gift size={15} /> {loading ? '发送中…' : '发红包'}
        </button>
      </div>
    </Modal>
  );
}

// ---------------------------------------------------------------- 开红包
export function RedPacketOpenModal({ session, message, toast, onClose, onChanged }) {
  const redPacketId = message?.body?.redPacketId ? String(message.body.redPacketId) : '';
  const [basic, setBasic] = useState(null);
  const [detail, setDetail] = useState(null);
  const [loading, setLoading] = useState(true);
  const [opening, setOpening] = useState(false);
  const [error, setError] = useState('');
  const [receiveResult, setReceiveResult] = useState(null);

  const load = async () => {
    if (!redPacketId) return;
    try {
      const [basicRes, detailRes] = await Promise.allSettled([
        api('GET', '/chat/redPacket/basic', { token: session.token, query: { redPacketId } }),
        api('GET', '/chat/redPacket/', { token: session.token, query: { redPacketId, pageNum: 1, pageSize: 20 } }),
      ]);
      if (basicRes.status === 'fulfilled') setBasic(basicRes.value);
      if (detailRes.status === 'fulfilled') setDetail(detailRes.value);
    } catch {
      // 忽略，下面还会显示 message 里的祝福语
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    load();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [redPacketId]);

  const receive = async () => {
    if (!redPacketId) {
      setError('缺少红包 ID');
      return;
    }
    setError('');
    setOpening(true);
    try {
      const result = await api('POST', '/chat/redPacket/receive', {
        token: session.token,
        body: { userId: raw(session.userId), redPacketId: raw(redPacketId) },
      });
      setReceiveResult(result);
      toast(result?.amount ? `领取成功：${result.amount} 元` : (result?.message || '已领取'), 'ok');
      await load();
      onChanged && onChanged();
    } catch (err) {
      setError(err.message || '领取失败');
    } finally {
      setOpening(false);
    }
  };

  const wrapperText = detail?.redPacketWrapperText || message?.body?.redPacketWrapperText || '恭喜发财';
  const records = detail?.receiveRecords || [];
  const statusText = (() => {
    switch (Number(basic?.status)) {
      case 0:
        return '进行中';
      case 1:
        return '已领完';
      case 2:
        return '已过期';
      default:
        return '';
    }
  })();

  return (
    <Modal title="红包" onClose={onClose}>
      <div className="rp-card">
        <div className="rp-card-top">
          <Gift size={22} />
          <span>{wrapperText}</span>
        </div>
        <div className="rp-card-body">
          {loading ? (
            <div className="empty-tip">加载中…</div>
          ) : (
            <>
              <div className="rp-card-amount">
                {detail?.senderNickname ? `${detail.senderNickname} 的红包` : '红包'}
              </div>
              <div className="rp-card-sub">
                总金额 {basic?.totalAmount ?? detail?.totalAmount ?? '-'} 元 · 共 {basic?.totalCount ?? detail?.totalCount ?? '-'} 个
                {statusText ? ` · ${statusText}` : ''}
              </div>
              <div className="rp-card-sub">
                已领取 {basic?.receivedCount ?? detail?.receivedCount ?? 0} 个 / {basic?.receivedAmount ?? detail?.receivedAmount ?? '0.00'} 元
              </div>
              {receiveResult && (
                <div className="rp-result">
                  {receiveResult.amount ? `你领到了 ${receiveResult.amount} 元` : (receiveResult.message || '已处理')}
                </div>
              )}
              {records.length > 0 && (
                <div className="rp-records">
                  {records.map((record, index) => (
                    <div key={`${record.receiverId}-${index}`} className="rp-record">
                      <span>{record.receiverNickname || String(record.receiverId)}</span>
                      <span>{record.amount} 元</span>
                    </div>
                  ))}
                </div>
              )}
            </>
          )}
        </div>
      </div>
      <ErrorLine error={error} />
      <div className="modal-footer">
        <button className="btn ghost" onClick={onClose}>关闭</button>
        <button className="btn primary" onClick={receive} disabled={opening || loading}>
          <Gift size={15} /> {opening ? '领取中…' : '打开红包'}
        </button>
      </div>
    </Modal>
  );
}
