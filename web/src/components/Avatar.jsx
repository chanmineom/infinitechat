import { useEffect, useState } from 'react';
import { colorFor, initialsOf } from '../format.js';

export default function Avatar({ src, name, size = 40, className = '' }) {
  const [broken, setBroken] = useState(false);

  // 换了头像地址后允许重新尝试加载，否则会一直停留在首字母/占位图。
  useEffect(() => {
    setBroken(false);
  }, [src]);
  const style = {
    width: size,
    height: size,
    minWidth: size,
    fontSize: Math.max(11, Math.round(size * 0.36)),
  };

  if (src && !broken) {
    return (
      <img
        className={`avatar ${className}`}
        style={style}
        src={src}
        alt={name || ''}
        onError={() => setBroken(true)}
      />
    );
  }

  return (
    <div
      className={`avatar avatar-initial ${className}`}
      style={{ ...style, background: colorFor(name || '?') }}
      aria-hidden="true"
    >
      {initialsOf(name)}
    </div>
  );
}
