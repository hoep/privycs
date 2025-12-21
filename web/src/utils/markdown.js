
/**
 * Simple Markdown Parser
 * Handles: Headers, Lists, Links, Inline Code, Code Blocks, Paragraphs
 */
export function parseMarkdown(text) {
    if (!text) return '';

    // Escape HTML to prevent XSS (basic)
    let html = text
        .replace(/&/g, '&amp;')
        .replace(/</g, '&lt;')
        .replace(/>/g, '&gt;');

    // Headers
    html = html.replace(/^### (.*$)/gim, '<h3>$1</h3>');
    html = html.replace(/^## (.*$)/gim, '<h2>$1</h2>');
    html = html.replace(/^# (.*$)/gim, '<h1>$1</h1>');

    // Blockquotes
    html = html.replace(/^\> (.*$)/gim, '<blockquote>$1</blockquote>');

    // Code Blocks
    html = html.replace(/```([^`]+)```/g, '<pre><code>$1</code></pre>');

    // Inline Code
    html = html.replace(/`([^`]+)`/g, '<code>$1</code>');

    // Images
    html = html.replace(/!\[([^\]]+)\]\(([^)]+)\)/g, '<img src="$2" alt="$1" class="img-fluid" />');

    // Links
    html = html.replace(/\[([^\]]+)\]\(([^)]+)\)/g, '<a href="$2" target="_blank">$1</a>');

    // Unordered Lists
    // This is a bit tricky with regex, simplified approach:
    // Convert * item to <li>item</li>, then wrap consecutive lis in <ul>
    html = html.replace(/^\s*[\-\*] (.*$)/gim, '<li>$1</li>');

    // Paragraphs (double newlines)
    // We need to be careful not to break tags we just created.
    // A simple strategy is to split by double newline and wrap generic text in <p>
    // But strictly replacing \n\n with </p><p> is often easier
    html = html.replace(/\n\n/g, '</p><p>');

    // Wrap the whole thing? Not necessarily, but let's handle the list wrapping if possible or let CSS handle it.
    // For robustness, this simple parser doesn't do nested lists well.
    // We can try to wrap <li> groups.
    html = html.replace(/(<li>.*<\/li>)/gim, '<ul>$1</ul>');
    // cleanup duplicate ul tags if regex matched individual lines
    html = html.replace(/<\/ul>\s*<ul>/gim, '');

    return html;
}
