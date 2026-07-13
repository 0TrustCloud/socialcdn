(function () {
    'use strict';

    function esc(s) {
        const d = document.createElement('div');
        d.textContent = s || '';
        return d.innerHTML;
    }

    function snippetForKind(kind, url, title) {
        const t = title || kind || 'media';
        return '![' + t + '](' + url + ')';
    }

    function composeAttach(target, url, title, kind) {
        if (typeof window.williwawComposeAttach === 'function') {
            return window.williwawComposeAttach(target, {
                url: url,
                title: title,
                kind: kind,
                preview: url
            });
        }
        return false;
    }

    function composeInsertMarkdown(target, text) {
        if (typeof window.williwawComposeInsert === 'function') {
            return window.williwawComposeInsert(target, text);
        }
        return false;
    }

    function insertInto(target, text) {
        if (!target) return;
        if (composeInsertMarkdown(target, text)) return;
        if (target.tagName === 'TEXTAREA' || (target.tagName === 'INPUT' && (target.type === 'text' || target.type === 'url' || target.type === 'search'))) {
            const start = target.selectionStart != null ? target.selectionStart : target.value.length;
            const end = target.selectionEnd != null ? target.selectionEnd : target.value.length;
            const before = target.value.slice(0, start);
            const after = target.value.slice(end);
            const glue = before && !before.endsWith('\n') ? '\n' : '';
            target.value = before + glue + text + (after ? '\n' + after : '');
            target.focus();
            target.dispatchEvent(new Event('input', { bubbles: true }));
            return;
        }
        if (target.isContentEditable) {
            target.textContent = (target.textContent || '') + (target.textContent ? '\n' : '') + text;
            target.focus();
        }
    }

    const WILLIWAW_URL = 'https://williwaw.app';

    function formatUploadError(status, raw) {
        let msg = raw || 'upload failed';
        let williwaw = WILLIWAW_URL;
        let rateLimited = status === 429;
        try {
            const err = JSON.parse(raw);
            if (err.error === 'dbsc_required') {
                msg = 'Hardware-bound session required — complete device binding in settings.';
            } else if (err.error === 'rate_limit' || status === 429) {
                rateLimited = true;
                msg = err.message || err.hint ||
                    'Upload limit reached (5 per 20 minutes). Post on williwaw.app instead, then share the link in chat.';
                if (err.williwaw_url) williwaw = err.williwaw_url;
            } else if (err.error === 'payload_too_large' || status === 413) {
                rateLimited = true; // reuse williwaw nudge confirm flow
                msg = err.message ||
                    'File is too large for chat upload. Post it on williwaw.app and share the link instead.';
                if (err.williwaw_url) williwaw = err.williwaw_url;
            } else if (err.message) {
                msg = err.message;
            } else if (err.error) {
                msg = err.error;
            }
        } catch (_) { /* plain text */ }
        if (rateLimited || /rate limit/i.test(msg)) {
            rateLimited = true;
            if (!/williwaw/i.test(msg)) {
                msg = 'Upload limit reached (5 per 20 minutes). Post on williwaw.app instead, then share the link in chat.';
            }
        }
        return { msg: msg, williwaw: williwaw, rateLimited: rateLimited };
    }

    async function uploadFile(file, title) {
        const fd = new FormData();
        fd.append('file', file);
        if (title) fd.append('title', title);
        const res = await fetch('/api/cdn/upload', {
            method: 'POST',
            body: fd,
            credentials: 'same-origin',
            headers: { 'Accept': 'application/json', 'X-Requested-With': 'fetch' }
        });
        if (!res.ok) {
            const raw = await res.text();
            const info = formatUploadError(res.status, raw);
            const err = new Error(info.msg);
            err.rateLimited = info.rateLimited;
            err.williwaw = info.williwaw;
            throw err;
        }
        return res.json();
    }

    function nudgeWilliwaw(err) {
        const url = (err && err.williwaw) || WILLIWAW_URL;
        const msg = (err && err.message) ||
            'Upload limit reached (5 per 20 minutes). Post on williwaw.app instead, then share the link in chat.';
        const go = window.confirm(msg + '\n\nOpen williwaw.app now?');
        if (go) {
            window.open(url, '_blank', 'noopener,noreferrer');
        }
    }

    function ensureInput(btn) {
        let input = btn._cdnInput;
        if (input) return input;
        input = document.createElement('input');
        input.type = 'file';
        input.accept = 'image/*,audio/*,video/mp4,video/webm';
        input.style.display = 'none';
        input.addEventListener('change', async () => {
            const file = input.files && input.files[0];
            input.value = '';
            if (!file) return;
            const targetSel = btn.getAttribute('data-cdn-target');
            const target = targetSel ? document.querySelector(targetSel) : null;
            const prev = btn.textContent;
            btn.disabled = true;
            btn.textContent = 'Uploading…';
            try {
                const data = await uploadFile(file, file.name);
                const url = data.url || '';
                if (!url) throw new Error('no url in response');
                const kind = (data.kind || 'image').toLowerCase();
                const label = data.title || file.name || 'Photo';
                if (target && composeAttach(target, url, label, kind)) {
                    document.dispatchEvent(new CustomEvent('socialcdn:upload', { detail: { url, kind, title: label, target: targetSel } }));
                    return;
                }
                const text = snippetForKind(kind, url, label);
                if (target) {
                    insertInto(target, text);
                }
                document.dispatchEvent(new CustomEvent('socialcdn:upload', { detail: { url, kind, title: label, target: targetSel } }));
                if (!target && navigator.clipboard && navigator.clipboard.writeText) {
                    await navigator.clipboard.writeText(text);
                    btn.textContent = 'Copied!';
                    setTimeout(() => { btn.textContent = prev; }, 1200);
                    return;
                }
            } catch (err) {
                if (err && err.rateLimited) {
                    nudgeWilliwaw(err);
                } else {
                    alert((err && err.message) || 'Upload failed');
                }
            } finally {
                btn.disabled = false;
                if (btn.textContent === 'Uploading…') btn.textContent = prev;
            }
        });
        document.body.appendChild(input);
        btn._cdnInput = input;
        return input;
    }

    document.addEventListener('click', (e) => {
        const btn = e.target.closest('[data-cdn-target], .cdn-upload-btn');
        if (!btn) return;
        e.preventDefault();
        ensureInput(btn).click();
    });

    window.socialCDN = {
        uploadFile,
        insertInto,
        snippetForKind,
        esc
    };
})();