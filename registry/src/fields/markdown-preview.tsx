import Markdown from 'react-markdown';
import remarkGfm from 'remark-gfm';
import { prose } from '@/components/tungsten/lib/prose';

// react-markdown builds React elements, never raw HTML: HTML in the source
// shows as text, and unsafe link URLs are dropped. Saved Markdown is
// rendered on the server (richtext.Markdown), with the same GitHub
// extensions.
export default function MarkdownPreview({ source }: { source: string }) {
  return (
    <div className={prose}>
      <Markdown remarkPlugins={[remarkGfm]} skipHtml>
        {source}
      </Markdown>
    </div>
  );
}
