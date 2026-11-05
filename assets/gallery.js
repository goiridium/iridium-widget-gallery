// Iridium Widget Gallery: the few behaviours the server-rendered widgets need.
// Everything is delegated from the document, so widgets swapped in by htmx
// (page navigation, polling) work without setup, and nothing here needs
// Alpine or inline scripts (CSP mode).
(function () {
    if (window.__irwgReady) return;
    window.__irwgReady = true;

    const COPIED_FOR = 1500;

    // A Clipboard API call that neither resolves nor fails this soon counts as
    // refused, so the click's user activation is still fresh for the fallback.
    const CLIPBOARD_WAIT = 1000;

    async function copyText(text) {
        if (navigator.clipboard && window.isSecureContext) {
            try {
                await Promise.race([
                    navigator.clipboard.writeText(text),
                    new Promise((_, reject) => setTimeout(() => reject(new Error('clipboard timeout')), CLIPBOARD_WAIT)),
                ]);
                return;
            } catch (error) {
                // Refused (embedded browsers, permission policy): fall back below.
            }
        }
        // Plain-http servers have no Clipboard API, and some browsers refuse it.
        const area = document.createElement('textarea');
        area.value = text;
        area.setAttribute('readonly', '');
        area.style.position = 'fixed';
        area.style.opacity = '0';
        document.body.appendChild(area);
        area.select();
        try {
            if (!document.execCommand('copy')) throw new Error('copy refused');
        } finally {
            area.remove();
        }
    }

    function onCopy(button) {
        copyText(button.getAttribute('data-irwg-copy') || '').then(() => {
            button.setAttribute('data-copied', '');
            clearTimeout(button.__irwgTimer);
            button.__irwgTimer = setTimeout(() => button.removeAttribute('data-copied'), COPIED_FOR);
        }).catch(() => {
            button.setAttribute('data-copy-failed', '');
            setTimeout(() => button.removeAttribute('data-copy-failed'), COPIED_FOR);
        });
    }

    function onReveal(button) {
        const secret = button.closest('[data-irwg-secret]');
        const text = secret && secret.querySelector('[data-irwg-secret-text]');
        if (!text) return;
        const revealed = !secret.hasAttribute('data-revealed');
        secret.toggleAttribute('data-revealed', revealed);
        button.setAttribute('aria-pressed', String(revealed));
        text.textContent = revealed ? text.getAttribute('data-value') : text.getAttribute('data-masked');
    }

    document.addEventListener('click', event => {
        const target = event.target instanceof Element ? event.target : null;
        if (!target) return;
        const copy = target.closest('[data-irwg-copy]');
        if (copy) {
            event.preventDefault();
            onCopy(copy);
            return;
        }
        const reveal = target.closest('[data-irwg-reveal]');
        if (reveal) {
            event.preventDefault();
            onReveal(reveal);
        }
    });

    // A failed background reload raises no toast; the next poll tries again.
    // Only the polling element's own request is quiet: an action button
    // inside it still reports its errors. Iridium shows its toasts from
    // listeners on <body>, which this capture listener on the document runs
    // before.
    function quietPollFailure(event) {
        const target = event.target instanceof Element ? event.target : null;
        if (target && target.matches('[data-irwg-poll]')) event.stopPropagation();
    }

    // An action's ctx.Refresh(...) names other widgets to render again; each
    // reloads from its own route and morphs in place.
    document.addEventListener('irwg:refresh', event => {
        const detail = event.detail || {};
        const ids = detail.ids || (detail.value && detail.value.ids) || [];
        for (const id of ids) {
            const el = document.getElementById(id);
            const src = el && el.getAttribute('data-irwg-src');
            if (src && window.htmx) window.htmx.ajax('GET', src, { target: el, swap: 'outerMorph' });
        }
    });
    for (const type of ['htmx:error', 'htmx:response:error']) {
        document.addEventListener(type, quietPollFailure, true);
    }
})();
