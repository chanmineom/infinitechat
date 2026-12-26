import { Clock, AlertCircle, Check, Gift } from 'lucide-react';
import Avatar from './Avatar.jsx';
import { formatMessageTime } from '../format.js';

export default function MessageBubble({ message, isOwn, isGroup, onOpenRedPacket }) {
  const body = message.body || {};
  const type = Number(message.type);

  let content;
  if (type === 3) {
    content = (
      <button type="button" className="rp-bubble" onClick={() => onOpenRedPacket && onOpenRedPacket(message)}>
        <span className="rp-icon"><Gift size={22} /></span>
        <span className="rp-text">
          <span className="rp-title">{body.redPacketWrapperText || '红包'}</span>
          <span className="rp-sub">点击领取红包</span>
        </span>
      </button>
    );
  } else if (type === 1) {
    content = body.content ? (
      <img className="msg-image" src={body.content} alt="图片消息" loading="lazy" />
    ) : (
      <div className="msg-text">[图片]</div>
    );
  } else if (type === 2) {
    content = <div className="msg-emoji">{body.content || '[表情]'}</div>;
  } else {
    content = <div className="msg-text">{body.content || ''}</div>;
  }

  let statusIcon = null;
  if (isOwn) {
    if (message._localStatus === 'sending') statusIcon = <Clock size={12} />;
    else if (message._localStatus === 'failed') statusIcon = <AlertCircle size={12} className="msg-failed" />;
    else statusIcon = <Check size={12} />;
  }

  return (
    <div className={`msg-row ${isOwn ? 'own' : 'other'}`}>
      {!isOwn && isGroup && <Avatar src={message.avatar} name={message.nickname} size={32} />}
      <div className="msg-main">
        {!isOwn && isGroup && message.nickname && <div className="msg-sender">{message.nickname}</div>}
        <div className={`msg-bubble ${isOwn ? 'own' : 'other'} ${type === 3 ? 'is-redpacket' : ''}`}>
          {content}
          <div className="msg-meta">
            <span>{formatMessageTime(message.createdTime)}</span>
            {statusIcon}
          </div>
        </div>
      </div>
    </div>
  );
}
