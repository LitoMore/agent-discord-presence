import {createRoot} from 'react-dom/client';
import Markdown from 'react-markdown';
import {ArrowLeft} from 'lucide-react';
import policy from '../../../PRIVACY.md?raw';
import {Layout, home} from './layout';

const headings = [...policy.matchAll(/^## (.+)$/gm)].map(match => match[1]);
const slug = (text: string) => text.toLowerCase().replace(/[^a-z0-9]+/g, '-');

createRoot(document.getElementById('root')!).render(
  <Layout privacy>
    <div className="policy wrap">
      <aside>
        <a href={home}><ArrowLeft size={16}/> Back to home</a>
        <nav aria-label="Privacy sections">
          {headings.map(label => <a key={label} href={'#' + slug(label)}>{label}</a>)}
        </nav>
      </aside>
      <article>
        <Markdown components={{h2: ({children}) => <h2 id={slug(String(children))}>{children}</h2>}}>{policy}</Markdown>
      </article>
    </div>
  </Layout>
);
