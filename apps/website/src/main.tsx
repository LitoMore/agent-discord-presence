import {useEffect, useState} from 'react';
import {createRoot} from 'react-dom/client';
import {Activity, ArrowDown, ArrowUpRight, Check, Copy, Gamepad2, Monitor, Terminal, MessageSquareText, Timer} from 'lucide-react';
import {Layout, docs, logo, repo} from './layout';
import sky from './skyline.svg';
import codex from '../../desktop/assets/agents/codex-color.png';
import claude from '../../desktop/assets/agents/claude-code.png';
import opencode from '../../desktop/assets/agents/opencode-dark.svg';
import opencodeLight from '../../desktop/assets/agents/opencode-light.svg';
import pi from '../../desktop/assets/agents/pi.svg';
import antigravity from '../../desktop/assets/agents/antigravity-color.png';
import deepseek from '../../desktop/assets/agents/deepseek-color.png';

const agents = [
  {name: 'Codex', icon: codex, title: 'Building a pixel editor', subtitle: 'Adding a color picker'},
  {name: 'Claude Code', icon: claude, title: 'Refactoring the API', subtitle: 'Simplifying error handling'},
  {name: 'OpenCode', icon: opencode, tile: opencodeLight, title: 'Tuning a search index', subtitle: 'Testing query performance'},
  {name: 'Pi', icon: pi, title: 'Writing a CLI', subtitle: 'Adding shell completions'},
  {name: 'DeepSeek Harness', icon: deepseek, title: 'Training a classifier', subtitle: 'Checking validation scores'},
  {name: 'Antigravity', icon: antigravity, title: 'Coding with Antigravity', subtitle: 'Antigravity session'},
  {name: 'ChatGPT', icon: logo, title: 'Planning a trip', subtitle: 'A weekend in Kyoto'},
];

function Elapsed() {
  const [seconds, setSeconds] = useState(18 * 60 + 36);
  useEffect(() => {
    const id = window.setInterval(() => setSeconds(value => value + 1), 1000);
    return () => window.clearInterval(id);
  }, []);
  return <span className="time"><Timer size={15}/>{Math.floor(seconds / 60)}:{String(seconds % 60).padStart(2, '0')} elapsed</span>;
}

function Preview({agent}: {agent: typeof agents[number]}) {
  return <div className="scene">
    <div className="orbit"/><div className="orbit second"/>
    <div className="stars" aria-hidden="true"><i/><i/><i/><i/></div>
    <section className="profile" id="preview" aria-label="Example Discord profile">
      <img alt="" className="sky" src={sky}/>
      <div className="identity">
        <div className="avatar"><img src={logo} alt=""/></div>
        <div><strong>Pixel</strong><span>@pixel</span></div>
        <span className="example">PREVIEW</span>
      </div>
      <div className="activity">
        <div className="playing"><Gamepad2 size={17}/>Playing a game</div>
        <div className="game">
          <div className="tile"><img src={agent.tile ?? agent.icon} alt=""/></div>
          <div className="details">
            <strong>{agent.title}</strong>
            <span>Working with {agent.name}</span>
            <span>{agent.subtitle}</span>
            <Elapsed/>
          </div>
        </div>
      </div>
    </section>
  </div>;
}

const guides = [
  {name: 'CLI', icon: Terminal, title: 'Connect a coding agent', text: 'Open Discord and sign in. With Node.js 22 or newer on your PATH, install ADP, start the service, then follow the setup wizard for your agent.',
    command: 'npm install --global agent-discord-presence\nadp start -b\nadp setup', link: docs + '#connect-your-agents', more: 'Agent setup guide'},
  {name: 'ChatGPT', icon: MessageSquareText, title: 'Try the desktop plugin', text: 'For the local preview, run these commands in a checkout of the repository with Node.js 22+ and the Codex CLI. Open a new local ChatGPT desktop thread and ask the plugin to share a title.',
    command: 'npm ci\nnpm run build:chatgpt\ncodex plugin marketplace add ./build/chatgpt\ncodex plugin add agent-discord-presence@adp-local', link: docs + '#chatgpt-desktop', more: 'Desktop plugin guide'},
  {name: 'Desktop app', icon: Monitor, title: 'Manage sessions in the tray', text: 'Build the native app from the repository with Go 1.27.4+ and Node.js 22+. Open Agents to set up an integration, pin a session or change your display settings.',
    command: 'npm ci\nnpm run desktop:install\nnpm run desktop', link: repo + '/tree/main/apps/desktop', more: 'Desktop build guide'},
];

function Command({command}: {command: string}) {
  const [result, setResult] = useState('');
  useEffect(() => {
    if (!result) return;
    const id = window.setTimeout(() => setResult(''), 2500);
    return () => window.clearTimeout(id);
  }, [result]);
  async function copy() {
    try { await navigator.clipboard.writeText(command); setResult('Copied'); }
    catch { setResult('Select text to copy'); }
  }
  return <div className="terminal">
    <div><span><Terminal size={16}/>Terminal</span><button onClick={copy} aria-live="polite">
      {result === 'Copied' ? <Check size={15}/> : <Copy size={15}/>} {result || 'Copy'}
    </button></div>
    <pre><code>{command.split('\n').map(line => <span key={line}>{line}{'\n'}</span>)}</code></pre>
  </div>;
}

function Setup() {
  const [choice, setChoice] = useState(0);
  const guide = guides[choice];
  return <section className="setup wrap" id="setup">
    <div>
      <h2>Get started</h2>
      <div role="group" aria-label="Choose installation method" className="tabs">
        {guides.map(({name, icon: Icon}, i) => <button key={name} aria-pressed={choice === i} onClick={() => setChoice(i)}><Icon size={16}/>{name}</button>)}
      </div>
      <h3>{guide.title}</h3><p>{guide.text}</p>
      <a className="text-link" href={guide.link}>{guide.more} <ArrowUpRight size={17}/></a>
    </div>
    <Command command={guide.command} key={guide.name}/>
  </section>;
}

function Home() {
  const [index, select] = useState(0);
  const agent = agents[index];
  return <Layout>
    <section className="hero wrap">
      <div className="intro">
        <div className="eyebrow"><Activity size={18}/> Discord Rich Presence</div>
        <h1>Your agent,<br/><em>live on Discord.</em></h1>
        <p>Show friends what you’re building, which agent you’re using and how long you’ve been at it. One local service keeps your activity in sync.</p>
        <div className="actions">
          <a href="#setup" className="primary">Get started <ArrowDown size={18}/></a>
          <a href={docs}>Read the docs <ArrowUpRight size={17}/></a>
        </div>
      </div>
      <Preview agent={agent}/>
    </section>
    <section className="switcher wrap" aria-label="Interactive preview">
      <div className="rule"><span>Choose an agent to preview</span></div>
      <div className="agents" role="group" aria-label="Preview agent">
        {agents.map(({name, icon}, i) =>
          <button key={name} onClick={() => select(i)} aria-pressed={index === i} aria-controls="preview">
            <img src={icon} alt=""/>{name}
          </button>)}
      </div>
      <div className="sr-only" aria-live="polite">{agent.name} preview. {agent.title}. {agent.subtitle}.</div>
    </section>
    <Setup/>
    <section className="faq wrap">
      <h2>Good to know</h2>
      <div>
        <details><summary>What can my friends see?</summary><p>Your selected activity can include a title, details, images and elapsed time. Discord activity sharing settings determine visibility. Use the <a href={docs + '#summary-title-layout'}>display settings</a> to choose what appears.</p></details>
        <details><summary>What happens when I use multiple agents?</summary><p>ADP shows one session at a time. Active work takes priority over idle sessions, and you can pin a session from the desktop app or CLI.</p></details>
        <details><summary>Does ChatGPT update my status automatically?</summary><p>The ChatGPT skill shares a title on request. All local threads share one activity, which expires after 30 minutes by default. The plugin also includes eight optional Codex hooks for automatic updates. Trust only one set of ADP hooks in Codex to avoid duplicate updates.</p></details>
        <details><summary>Does my chat history leave my computer?</summary><p>The ChatGPT skill sends the chosen title and subtitle to ADP. Trusted Codex hooks and other coding agent integrations can send up to 4,000 characters of an assistant reply to your configured model when automatic summaries are enabled. <a href="privacy/">Read the privacy policy</a>.</p></details>
      </div>
    </section>
  </Layout>;
}

createRoot(document.getElementById('root')!).render(<Home/>);
