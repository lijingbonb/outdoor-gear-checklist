import React, { useState } from 'react';
import { toast } from 'sonner';
import { Dialog, DialogContent, DialogHeader, DialogTitle, DialogDescription } from './Dialog';
import { Button } from './Button';
import { Input } from './Input';
import { useAuth } from '../context/AuthContext';

// 登录 / 注册弹窗。只负责认证本身;登录成功后的数据合并由 App 通过 onAuthed 回调处理。
export default function AuthDialog({ open, onOpenChange, onAuthed }) {
  const { login, register } = useAuth();
  const [mode, setMode] = useState('login');
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [loading, setLoading] = useState(false);

  const submit = async () => {
    if (loading) return;
    if (!email.trim() || !password) {
      toast.error('请输入邮箱和密码');
      return;
    }
    setLoading(true);
    try {
      if (mode === 'login') await login(email.trim(), password);
      else await register(email.trim(), password);
      toast.success(mode === 'login' ? '登录成功' : '注册成功');
      onOpenChange(false);
      setEmail('');
      setPassword('');
      if (onAuthed) onAuthed();
    } catch (e) {
      toast.error(e.message || '操作失败');
    } finally {
      setLoading(false);
    }
  };

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="max-w-sm">
        <DialogHeader>
          <DialogTitle>{mode === 'login' ? '登录' : '注册'}</DialogTitle>
        </DialogHeader>
        <div className="space-y-3 mt-2">
          <Input
            type="email"
            aria-label="邮箱"
            autoComplete="email"
            placeholder="邮箱"
            value={email}
            onChange={(e) => setEmail(e.target.value)}
            autoFocus
          />
          <Input
            type="password"
            aria-label="密码"
            autoComplete={mode === 'login' ? 'current-password' : 'new-password'}
            placeholder="密码(至少 6 位)"
            value={password}
            onChange={(e) => setPassword(e.target.value)}
            onKeyDown={(e) => {
              if (e.key === 'Enter') submit();
            }}
          />
          <Button className="w-full" onClick={submit} disabled={loading}>
            {loading ? '请稍候…' : mode === 'login' ? '登录' : '注册'}
          </Button>
          <button
            type="button"
            className="w-full text-xs text-neutral-500 hover:text-neutral-800 py-1"
            onClick={() => setMode(mode === 'login' ? 'register' : 'login')}
          >
            {mode === 'login' ? '没有账号?去注册' : '已有账号?去登录'}
          </button>
          <DialogDescription className="text-[11px] text-neutral-400 text-center leading-relaxed">
            登录后数据会同步到云端;不登录也能用,数据留在本机浏览器。
          </DialogDescription>
        </div>
      </DialogContent>
    </Dialog>
  );
}
