import { Bell, Settings, Search, UserPlus, Users, Check, X, MessageCircle, UserRound, MoreHorizontal } from 'lucide-react';
import Avatar from './Avatar.jsx';
import { formatChatTime, applyStatusLabel } from '../format.js';

function ChatList({ items, selected, onSelectChat, onGoContacts, hasAnyChat }) {
  if (!hasAnyChat) {
    return (
      <div className="list-empty">
        <MessageCircle size={36} />
        <p>还没有聊天</p>
        <button className="btn primary small" onClick={onGoContacts}>去联系人添加好友</button>
      </div>
    );
  }
  if (items.length === 0) {
    return <div className="list-empty"><p>没有匹配的会话</p></div>;
  }
  return (
    <div className="chat-list">
      {items.map((item) => {
        const active = selected && String(selected.sessionId) === String(item.sessionId);
        return (
          <button
            key={item.sessionId}
            className={`chat-row ${active ? 'active' : ''}`}
            onClick={() => onSelectChat(item)}
          >
            <Avatar src={item.avatar} name={item.name} size={50} />
            <div className="chat-row-body">
              <div className="chat-row-top">
                <span className="chat-row-name">{item.name}</span>
                <span className="chat-row-time">{formatChatTime(item.lastTime)}</span>
              </div>
              <div className="chat-row-bottom">
                <span className="chat-row-preview">{item.lastText || '暂无消息'}</span>
                {item.unread > 0 && <span className="unread-badge">{item.unread > 99 ? '99+' : item.unread}</span>}
              </div>
            </div>
          </button>
        );
      })}
    </div>
  );
}

function ContactsList({ friends, groups, onSelectChat, onAddFriend, onCreateGroup, onOpenFriendDetail }) {
  const openFriend = (friend) => {
    if (!friend.sessionId) return;
    onSelectChat({
      sessionId: String(friend.sessionId),
      sessionType: 0,
      peerId: String(friend.userId),
      name: friend.nickname || String(friend.userId),
      avatar: friend.avatar,
      kind: 'friend',
    });
  };
  const openGroup = (group) => {
    onSelectChat({
      sessionId: String(group.sessionId),
      sessionType: 1,
      peerId: null,
      name: group.sessionName || `群聊 ${group.sessionId}`,
      avatar: group.avatar,
      kind: 'group',
      memberCount: group.memberCount,
      role: group.role,
    });
  };

  return (
    <div className="contacts-list">
      <div className="contacts-actions">
        <button className="btn subtle" onClick={onAddFriend}>
          <UserPlus size={16} /> 添加好友
        </button>
        <button className="btn subtle" onClick={onCreateGroup}>
          <Users size={16} /> 创建群聊
        </button>
      </div>

      <div className="list-section-title">好友 {friends.length > 0 && <span>{friends.length}</span>}</div>
      {friends.length === 0 ? (
        <div className="list-empty small"><p>还没有好友，点上方「添加好友」试试</p></div>
      ) : (
        friends.map((friend) => (
          <div
            key={friend.userId}
            className={`contact-row ${friend.sessionId ? '' : 'disabled'}`}
            onClick={() => openFriend(friend)}
          >
            <Avatar src={friend.avatar} name={friend.nickname} size={44} />
            <div className="contact-row-body">
              <div className="contact-row-name">
                {friend.nickname || friend.userId}
                {Number(friend.status) === 1 && <span className="tag danger">已拉黑</span>}
              </div>
              <div className="contact-row-sub">{friend.signature || (friend.sessionId ? '点击发消息' : '暂无会话')}</div>
            </div>
            <button
              type="button"
              className="icon-btn contact-more"
              title="好友资料"
              onClick={(e) => {
                e.stopPropagation();
                onOpenFriendDetail && onOpenFriendDetail(friend);
              }}
            >
              <MoreHorizontal size={18} />
            </button>
          </div>
        ))
      )}

      <div className="list-section-title">群聊 {groups.length > 0 && <span>{groups.length}</span>}</div>
      {groups.length === 0 ? (
        <div className="list-empty small"><p>还没有群聊</p></div>
      ) : (
        groups.map((group) => (
          <button key={group.sessionId} className="contact-row" onClick={() => openGroup(group)}>
            <Avatar src={group.avatar} name={group.sessionName} size={44} />
            <div className="contact-row-body">
              <div className="contact-row-name">{group.sessionName || `群聊 ${group.sessionId}`}</div>
              <div className="contact-row-sub">
                {group.memberCount ? `${group.memberCount} 位成员` : '群聊'}
              </div>
            </div>
          </button>
        ))
      )}
    </div>
  );
}

function ApplyList({ applies, onAcceptApply, onRejectApply }) {
  if (applies.length === 0) {
    return (
      <div className="list-empty">
        <UserRound size={36} />
        <p>暂无好友申请</p>
      </div>
    );
  }
  return (
    <div className="apply-list">
      {applies.map((apply) => {
        const incoming = Number(apply.isReceiver) === 1;
        const pending = incoming && (Number(apply.status) === 0 || Number(apply.status) === 3);
        return (
          <div key={`${apply.userId}-${apply.time}-${apply.status}`} className="apply-row">
            <Avatar src={apply.avatar} name={apply.nickname} size={44} />
            <div className="apply-body">
              <div className="apply-top">
                <span className="apply-name">{apply.nickname || apply.userId}</span>
                <span className="apply-time">{apply.time}</span>
              </div>
              <div className="apply-msg">{apply.msg || '请求添加好友'}</div>
              {incoming ? (
                pending ? (
                  <div className="apply-actions">
                    <button className="btn small primary" onClick={() => onAcceptApply(apply)}>
                      <Check size={14} /> 接受
                    </button>
                    <button className="btn small ghost" onClick={() => onRejectApply(apply)}>
                      <X size={14} /> 拒绝
                    </button>
                  </div>
                ) : (
                  <div className="apply-status">{applyStatusLabel(apply.status)}</div>
                )
              ) : (
                <div className="apply-status outgoing">我发送的 · {applyStatusLabel(apply.status)}</div>
              )}
            </div>
          </div>
        );
      })}
    </div>
  );
}

export default function Sidebar({
  session,
  tab,
  onTab,
  search,
  onSearch,
  chatItems,
  selected,
  onSelectChat,
  friends,
  groups,
  applies,
  applyUnread,
  notifUnread,
  onAddFriend,
  onCreateGroup,
  onOpenSettings,
  onOpenNotifications,
  onOpenFriendDetail,
  onAcceptApply,
  onRejectApply,
  wsStatus,
}) {
  const keyword = search.trim().toLowerCase();
  const filteredChats = keyword
    ? chatItems.filter((item) => `${item.name || ''}`.toLowerCase().includes(keyword))
    : chatItems;
  const hasAnyChat = chatItems.length > 0;

  return (
    <aside className="sidebar">
      <div className="sidebar-header">
        <button className="me-button" onClick={onOpenSettings} title="个人资料与设置">
          <Avatar src={session.avatar} name={session.nickname} size={40} />
          <div className="me-text">
            <div className="me-name">{session.nickname || session.account || '我'}</div>
            <div className="me-sub">
              <span className={`ws-dot ${wsStatus}`} />
              {wsStatus === 'connected' ? '实时服务已连接' : wsStatus === 'connecting' ? '连接中…' : '实时服务未连接'}
            </div>
          </div>
        </button>
        <div className="sidebar-header-actions">
          <button className="icon-btn" onClick={onOpenNotifications} title="系统通知">
            <Bell size={19} />
            {notifUnread > 0 && <span className="icon-badge">{notifUnread > 99 ? '99+' : notifUnread}</span>}
          </button>
          <button className="icon-btn" onClick={onOpenSettings} title="设置">
            <Settings size={19} />
          </button>
        </div>
      </div>

      <div className="sidebar-search">
        <Search size={16} />
        <input
          value={search}
          onChange={(e) => onSearch(e.target.value)}
          placeholder="搜索会话"
        />
      </div>

      <div className="sidebar-tabs">
        <button className={tab === 'chats' ? 'active' : ''} onClick={() => onTab('chats')}>聊天</button>
        <button className={tab === 'contacts' ? 'active' : ''} onClick={() => onTab('contacts')}>联系人</button>
        <button className={tab === 'applies' ? 'active' : ''} onClick={() => onTab('applies')}>
          申请
          {applyUnread > 0 && <span className="tab-badge">{applyUnread > 99 ? '99+' : applyUnread}</span>}
        </button>
      </div>

      <div className="sidebar-content">
        {tab === 'chats' && (
          <ChatList
            items={filteredChats}
            selected={selected}
            onSelectChat={onSelectChat}
            onGoContacts={() => onTab('contacts')}
            hasAnyChat={hasAnyChat}
          />
        )}
        {tab === 'contacts' && (
          <ContactsList
            friends={friends}
            groups={groups}
            onSelectChat={onSelectChat}
            onAddFriend={onAddFriend}
            onCreateGroup={onCreateGroup}
            onOpenFriendDetail={onOpenFriendDetail}
          />
        )}
        {tab === 'applies' && (
          <ApplyList applies={applies} onAcceptApply={onAcceptApply} onRejectApply={onRejectApply} />
        )}
      </div>
    </aside>
  );
}
