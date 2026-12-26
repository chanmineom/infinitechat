import { useEffect, useRef, useState } from 'react';
import { ArrowLeft, Users, Send, Gift, MessageCircle, ImagePlus, Smile, Loader2 } from 'lucide-react';
import Avatar from './Avatar.jsx';
import MessageBubble from './MessageBubble.jsx';

const EMOJIS = ['😀', '😂', '😍', '😘', '😭', '😡', '👍', '🎉', '❤️', '🤔', '👌', '🙏'];

export function EmptyChat({ hasChats }) {
  return (
    <div className="empty-chat">
      <div className="empty-chat-icon">
        <MessageCircle size={34} />
      </div>
      <h2>{hasChats ? '选择一个对话开始聊天' : '欢迎使用 InfiniteChat'}</h2>
      <p>
        {hasChats
          ? '从左侧选择好友或群聊，发送第一条消息。'
          : '还没有会话。到左侧「联系人」里添加好友或创建群聊。'}
      </p>
    </div>
  );
}

export default function ChatView({
  chat,
  session,
  messages,
  wsStatus,
  loadingOlder,
  onLoadOlder,
  onSendText,
  onSendEmoji,
  onSendImageFile,
  onOpenGroupInfo,
  onOpenRedPacketSend,
  onOpenRedPacket,
  onBack,
}) {
  const [text, setText] = useState('');
  const [showEmoji, setShowEmoji] = useState(false);
  const listRef = useRef(null);
  const inputRef = useRef(null);
  const fileRef = useRef(null);

  const last = messages.length > 0 ? messages[messages.length - 1] : null;
  const lastKey = last
    ? (last.messageId ? String(last.messageId) : (last._key || last.clientMessageId || ''))
    : '';

  useEffect(() => {
    setText('');
    setShowEmoji(false);
  }, [chat.sessionId]);

  // 只有最后一条消息变化/切换会话时才滚到底；加载更早的消息时保持当前位置。
  useEffect(() => {
    const box = listRef.current;
    if (box) box.scrollTop = box.scrollHeight;
  }, [lastKey, chat.sessionId]);

  const send = () => {
    const value = text.trim();
    if (!value) return;
    const ok = onSendText(value);
    if (ok !== false) {
      setText('');
      if (inputRef.current) {
        inputRef.current.style.height = 'auto';
        inputRef.current.focus();
      }
    }
  };

  const onKeyDown = (e) => {
    if (e.key === 'Enter' && !e.shiftKey && !e.nativeEvent.isComposing) {
      e.preventDefault();
      send();
    }
  };

  const onInput = (e) => {
    setText(e.target.value);
    e.target.style.height = 'auto';
    e.target.style.height = Math.min(e.target.scrollHeight, 140) + 'px';
  };

  const pickImage = async (event) => {
    const file = event.target.files && event.target.files[0];
    event.target.value = '';
    if (!file) return;
    await onSendImageFile(file);
  };

  const sendEmoji = (emoji) => {
    setShowEmoji(false);
    onSendEmoji(emoji);
  };

  const online = wsStatus === 'connected';

  return (
    <section className="chat-view">
      <header className="chat-header">
        <button className="icon-btn back-btn" onClick={onBack} title="返回会话列表">
          <ArrowLeft size={20} />
        </button>
        <Avatar src={chat.avatar} name={chat.name} size={42} />
        <div className="chat-header-text">
          <div className="chat-title">{chat.name}</div>
          <div className="chat-subtitle">
            {chat.sessionType === 1
              ? `${chat.memberCount ? chat.memberCount + ' ' : ''}位成员`
              : '私聊'}
            <span className={`header-ws ${wsStatus}`}>
              {online ? ' · 实时在线' : wsStatus === 'connecting' ? ' · 连接中' : ' · 实时未连接'}
            </span>
          </div>
        </div>
        <div className="chat-header-actions">
          {chat.sessionType === 1 && (
            <button className="icon-btn" onClick={onOpenGroupInfo} title="群聊信息">
              <Users size={20} />
            </button>
          )}
        </div>
      </header>

      <div className="messages" ref={listRef}>
        {messages.length === 0 ? (
          <div className="messages-empty">还没有消息，发送第一条消息吧</div>
        ) : (
          <>
            <button className="load-older-btn" onClick={onLoadOlder} disabled={loadingOlder}>
              {loadingOlder ? <><Loader2 size={14} className="spin" /> 加载中…</> : '加载更早的消息'}
            </button>
            {messages.map((message, index) => (
              <MessageBubble
                key={message.messageId ? String(message.messageId) : (message._key || message.clientMessageId || `${chat.sessionId}-${index}`)}
                message={message}
                isOwn={String(message.senderId) === String(session.userId)}
                isGroup={chat.sessionType === 1}
                onOpenRedPacket={onOpenRedPacket}
              />
            ))}
          </>
        )}
      </div>

      <footer className="composer-wrap">
        {showEmoji && (
          <div className="emoji-panel">
            {EMOJIS.map((emoji) => (
              <button key={emoji} type="button" className="emoji-item" onClick={() => sendEmoji(emoji)}>
                {emoji}
              </button>
            ))}
          </div>
        )}
        <div className="composer">
          <button className="icon-btn composer-action" onClick={onOpenRedPacketSend} title="发红包">
            <Gift size={21} />
          </button>
          <button
            className="icon-btn composer-action"
            onClick={() => fileRef.current && fileRef.current.click()}
            title="发送图片"
          >
            <ImagePlus size={21} />
          </button>
          <input ref={fileRef} type="file" accept="image/*" className="hidden-file" onChange={pickImage} />
          <button
            className="icon-btn composer-action"
            onClick={() => setShowEmoji((v) => !v)}
            title="发送表情"
          >
            <Smile size={21} />
          </button>
          <textarea
            ref={inputRef}
            className="composer-input"
            value={text}
            onChange={onInput}
            onKeyDown={onKeyDown}
            placeholder="写一条消息…（Enter 发送，Shift+Enter 换行）"
            rows={1}
          />
          <button className="send-btn" onClick={send} disabled={!text.trim()} title="发送">
            <Send size={19} />
          </button>
        </div>
      </footer>
    </section>
  );
}
