// Adds line numbers, a copy button and a full-screen view to the code blocks in
// a post, and folds very tall blocks behind a "show all" button. Without
// JavaScript the full code stays visible.
(function () {
  'use strict';

  // Keep in step with .code-block.is-collapsed in assets/css/style.scss.
  var COLLAPSED_HEIGHT = 420;
  // Don't fold a block just to hide a few lines.
  var MIN_HIDDEN_HEIGHT = 120;
  // Full screen keeps lines whole, unless one is too long to scroll through.
  var MAX_UNWRAPPED_LENGTH = 120;
  var TAB_SIZE = 4;

  var LABELS = {
    en: {
      copy: 'Copy',
      copied: 'Copied',
      failed: 'Copy failed',
      expand: 'Show all {n} lines',
      collapse: 'Show less',
      fullScreen: 'Full screen',
      close: 'Close',
      wrap: 'Wrap lines'
    },
    he: {
      copy: 'העתקה',
      copied: 'הועתק',
      failed: 'ההעתקה נכשלה',
      expand: 'הצגת כל {n} השורות',
      collapse: 'הצגת פחות',
      fullScreen: 'מסך מלא',
      close: 'סגירה',
      wrap: 'גלישת שורות'
    }
  };

  var LANGUAGES = {
    bash: 'Bash',
    go: 'Go',
    html: 'HTML',
    javascript: 'JavaScript',
    json: 'JSON',
    php: 'PHP',
    python: 'Python',
    ruby: 'Ruby',
    yaml: 'YAML'
  };

  var labels = LABELS[document.documentElement.lang] || LABELS.en;

  function createButton(className, text) {
    var button = document.createElement('button');
    button.type = 'button';
    button.className = className;
    button.dir = 'auto';
    button.textContent = text;
    return button;
  }

  // The text field has to sit inside an open dialog to be selectable.
  function legacyCopy(text, container) {
    var active = document.activeElement;
    var area = document.createElement('textarea');
    area.value = text;
    area.readOnly = true;
    area.style.position = 'fixed';
    area.style.opacity = '0';
    container.appendChild(area);
    area.select();
    var copied = false;
    try {
      copied = document.execCommand('copy');
    } catch (error) {
      copied = false;
    }
    area.remove();
    if (active) active.focus({ preventScroll: true });
    return copied ? Promise.resolve() : Promise.reject(new Error('Copy failed'));
  }

  // The Clipboard API is missing on plain HTTP and can be denied.
  function copyText(text, container) {
    if (!navigator.clipboard) return legacyCopy(text, container);
    return navigator.clipboard.writeText(text).catch(function () {
      return legacyCopy(text, container);
    });
  }

  function labelOf(source) {
    var match = source.className.match(/(?:^|\s)language-(\S+)/);
    if (!match || match[1] === 'plaintext') return '';
    return LANGUAGES[match[1]] || match[1];
  }

  // Blocks without a language get no colors from the site build. This covers the
  // basics that look alike in most languages. The class names match Rouge's.
  var TOKENS = [
    ['c1', /\B\/\/ .*/],
    ['nl', /"[^"\n]*"(?=\s*:)/],
    ['s2', /"[^"\n]*"/],
    ['gp', /^\$(?= )/],
    ['na', /^[A-Za-z][\w-]*(?=: )/],
    ['k', /\b(?:if|then|else|end|for|while|function|return|var)\b/],
    ['kc', /\b(?:true|false|null|nil)\b/],
    ['mi', /\b\d+(?:\.\d+)*s?\b/]
  ];
  var TOKEN_PATTERN = new RegExp(TOKENS.map(function (token) {
    return '(' + token[1].source + ')';
  }).join('|'), 'gm');

  function colorPlainCode(code) {
    var text = code.textContent;
    var parts = [];
    var end = 0;
    Array.from(text.matchAll(TOKEN_PATTERN)).forEach(function (match) {
      var token = document.createElement('span');
      token.className = TOKENS[match.slice(1).findIndex(Boolean)][0];
      token.textContent = match[0];
      parts.push(text.slice(end, match.index), token);
      end = match.index + match[0].length;
    });
    parts.push(text.slice(end));
    code.replaceChildren.apply(code, parts);
  }

  function createLine() {
    var line = document.createElement('span');
    line.className = 'code-line';
    return line;
  }

  // Splits highlighted code into one element per line. Tokens that span lines,
  // such as block comments, are repeated on each line. The numbers themselves
  // come from CSS, so they are never part of the text.
  function splitLines(code) {
    var lines = [createLine()];

    function append(node, wrappers) {
      if (node.nodeType !== Node.TEXT_NODE) {
        node.childNodes.forEach(function (child) {
          append(child, wrappers.concat(node));
        });
        return;
      }
      (node.data.match(/[^\n]*\n|[^\n]+/g) || []).forEach(function (text) {
        var piece = wrappers.reduceRight(function (inner, wrapper) {
          var clone = wrapper.cloneNode(false);
          clone.append(inner);
          return clone;
        }, document.createTextNode(text));
        lines[lines.length - 1].append(piece);
        if (text.endsWith('\n')) lines.push(createLine());
      });
    }

    code.childNodes.forEach(function (node) {
      append(node, []);
    });
    while (lines.length > 1 && !lines[lines.length - 1].textContent.trim()) lines.pop();

    lines.forEach(function (line) {
      var indent = line.textContent.match(/^[ \t]*/)[0].replace(/\t/g, ' '.repeat(TAB_SIZE));
      line.style.setProperty('--indent', Math.min(indent.length, 12) + 'ch');
    });
    code.replaceChildren.apply(code, lines);
    if (lines.length > 1) {
      code.classList.add('has-line-numbers');
      code.style.setProperty('--digits', String(lines.length).length + 'ch');
    }
    return lines.length;
  }

  function createCopyButton(text) {
    var button = createButton('code-block-copy', labels.copy);
    button.setAttribute('aria-live', 'polite');
    var resetTimer;
    button.addEventListener('click', function () {
      copyText(text, button.parentNode).then(function () {
        button.textContent = labels.copied;
      }, function () {
        button.textContent = labels.failed;
      }).then(function () {
        clearTimeout(resetTimer);
        resetTimer = setTimeout(function () {
          button.textContent = labels.copy;
        }, 2000);
      });
    });
    return button;
  }

  function createBar(label, buttons) {
    var bar = document.createElement('div');
    bar.className = 'code-block-bar';
    var title = document.createElement('span');
    title.className = 'code-block-language';
    title.dir = 'auto';
    title.textContent = label;
    var actions = document.createElement('div');
    actions.className = 'code-block-actions';
    actions.append.apply(actions, buttons);
    bar.append(title, actions);
    return bar;
  }

  function openFullScreen(block, source, label, text) {
    var viewer = document.createElement('dialog');
    viewer.className = 'code-viewer';
    viewer.setAttribute('aria-label', label || labels.fullScreen);

    var longest = Math.max.apply(null, text.split('\n').map(function (line) {
      return line.length;
    }));
    var wrap = createButton('code-viewer-wrap', labels.wrap);
    function setWrapped(wrapped) {
      viewer.classList.toggle('is-unwrapped', !wrapped);
      wrap.setAttribute('aria-pressed', String(wrapped));
    }
    setWrapped(longest > MAX_UNWRAPPED_LENGTH);
    wrap.addEventListener('click', function () {
      setWrapped(viewer.classList.contains('is-unwrapped'));
    });

    var close = createButton('code-viewer-close', labels.close);
    close.addEventListener('click', function () {
      viewer.close();
    });
    viewer.addEventListener('close', function () {
      viewer.remove();
    });

    var body = document.createElement('div');
    body.className = 'code-viewer-body';
    body.tabIndex = 0;
    body.append(source.cloneNode(true));
    viewer.append(createBar(label, [wrap, createCopyButton(text), close]), body);
    block.after(viewer);
    viewer.showModal();
  }

  function enhance(pre) {
    var source = pre.closest('div.highlighter-rouge') || pre;
    var text = pre.textContent.replace(/\n+$/, '');
    var label = labelOf(source);
    var code = pre.querySelector('code') || pre;
    if (!code.querySelector('span')) colorPlainCode(code);
    var lineCount = splitLines(code);

    var block = document.createElement('div');
    block.className = 'code-block';
    var buttons = [createCopyButton(text)];
    if (lineCount > 1 && window.HTMLDialogElement) {
      var fullScreen = createButton('code-block-full-screen', labels.fullScreen);
      fullScreen.addEventListener('click', function () {
        openFullScreen(block, source, label, text);
      });
      buttons.unshift(fullScreen);
    }
    source.before(block);
    block.append(createBar(label, buttons), source);

    if (pre.scrollHeight <= COLLAPSED_HEIGHT + MIN_HIDDEN_HEIGHT) return;

    var expandLabel = labels.expand.replace('{n}', lineCount);
    var toggle = createButton('code-block-toggle', expandLabel);
    toggle.setAttribute('aria-expanded', 'false');
    block.classList.add('is-collapsed');
    toggle.addEventListener('click', function () {
      var collapsed = block.classList.toggle('is-collapsed');
      toggle.setAttribute('aria-expanded', String(!collapsed));
      toggle.textContent = collapsed ? expandLabel : labels.collapse;
      // Folding a long block would otherwise leave the reader far below it.
      if (collapsed) block.scrollIntoView({ block: 'nearest' });
    });
    block.append(toggle);
  }

  document.querySelectorAll('.post-content pre').forEach(enhance);
})();
