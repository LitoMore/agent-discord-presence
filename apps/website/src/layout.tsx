import {ArrowUpRight} from 'lucide-react';
import type {ReactNode} from 'react';
import logo from '../../../plugins/chatgpt/agent-discord-presence/skills/discord-presence/assets/logo.webp';
import '@fontsource-variable/space-grotesk';
import '@fontsource-variable/dm-sans';
import './style.css';

export const repo = 'https://github.com/LitoMore/agent-discord-presence';
export const docs = repo + '/blob/main/USAGE.md';
export const home = import.meta.env.BASE_URL;
export {logo};

const icon = document.createElement('link');
icon.rel = 'icon';
icon.href = logo;
document.head.append(icon);

function Brand() {
  return <a className="brand" href={home}>
    <img src={logo} width="45" height="45" alt="" />
    <span>Agent Discord Presence</span>
  </a>;
}

export function Layout({children, privacy = false}: {children: ReactNode; privacy?: boolean}) {
  return <>
    <header className="wrap">
      <Brand />
      <nav aria-label="Main">
        <a href={home + '#setup'}>Setup</a>
        <a href={home + 'privacy/'} aria-current={privacy ? 'page' : undefined}>Privacy</a>
        <a className="github" href={repo}>GitHub <ArrowUpRight size={16}/></a>
      </nav>
    </header>
    <main>{children}</main>
    <footer className="wrap">
      <div><Brand/><p>Independent open-source software by <a href="https://github.com/LitoMore">LitoMore</a>.</p></div>
      <nav aria-label="Footer">
        <a href={repo + '/blob/main/LICENSE'}>MIT License</a>
        <a href={home + 'privacy/'}>Privacy</a>
        <a href={repo + '/issues'}>Support <ArrowUpRight size={14}/></a>
      </nav>
    </footer>
  </>;
}
