import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import {fileURLToPath} from 'node:url';
import {createDecipheriv, createHash, hkdfSync} from 'node:crypto';

const base = path.dirname(fileURLToPath(import.meta.url));
const sha = b => createHash('sha256').update(b).digest('hex');
const ensure = (ok, message) => { if (!ok) throw Error(message); };
const opts = process.argv.slice(2);
function arg(name, fallback) {
  const i = opts.indexOf(name);
  if (i < 0) return fallback;
  ensure(i + 1 < opts.length && !opts[i + 1].startsWith('--'), '缺少参数 ' + name);
  return opts.splice(i, 2)[1];
}

function run() {
  const home = os.homedir();
  const mode = arg('--only', 'all');
  // Keep the original all/desktop/linux/build delivery pinned to 0.8.2.
  const [version, manifestName] = mode === 'full' ? ['084', 'full-index.enc']
    : mode === 'stable' ? ['083', 'stable-index.enc']
    : mode === 'rc' ? ['083-rc1', 'rc-index.enc']
    : ['082', 'index.enc'];
  const context = `ora-p3-testkit/2076/native-${version}/v1/`;
  const output = path.resolve(arg('--out', path.join(home, 'Ora-2076-' + version)));
  const keyPath = arg('--key', ['p45-30.key', 'pa45-30.key'].map(n => path.join(home,n)).find(p => fs.existsSync(p)));
  ensure(!opts.length && ['all','desktop','linux','build','rc','stable','full'].includes(mode),
    'node restore.mjs [--key KEY_FILE] [--out NEW_DIR] [--only full|stable|rc|desktop|linux|build|all]');
  ensure(keyPath && fs.existsSync(keyPath), '找不到 P4.5 密钥。请用 --key 指定本机密钥文件的路径。');
  ensure(!fs.existsSync(output), '目标已存在，请改用 --out 指定一个新目录。');
  const hex = fs.readFileSync(keyPath,'utf8').trim();
  ensure(/^[0-9a-f]{64}$/i.test(hex), '密钥文件格式不正确。');
  const index = new Map();
  for (const line of fs.readFileSync(path.join(base,'SHA256SUMS'),'utf8').trim().split(/\r?\n/)) {
    const row = /^([a-f0-9]{64})  parts\/([a-z0-9-]+\.enc)$/.exec(line);
    ensure(row && !index.has(row[2]), '分卷清单无效。');
    index.set(row[2],row[1]);
  }
  const open = name => {
    ensure(index.has(name), '缺少分卷记录 ' + name);
    const data = fs.readFileSync(path.join(base,'parts',name));
    ensure(data.length >= 44 && sha(data) === index.get(name), '分卷校验失败 ' + name);
    // The authenticated 0.8.4 manifest reuses the exact original runtime blocks.
    const shared = mode === 'full' && /^linux-03-\d{3}\.enc$/.test(name);
    const aad = Buffer.from((shared ? 'ora-p3-testkit/2076/native-082/v1/' : context) + name);
    const key = hkdfSync('sha256',Buffer.from(hex,'hex'),data.subarray(0,16),aad,32);
    const dec = createDecipheriv('aes-256-gcm', key, data.subarray(16,28));
    dec.setAAD(aad);
    dec.setAuthTag(data.subarray(-16));
    const block = dec.update(data.subarray(28,-16));
    try { return Buffer.concat([block,dec.final()]); }
    catch { throw Error('密钥不匹配或内容认证失败。'); }
  };
  const manifest = JSON.parse(open(manifestName).toString('utf8'));
  ensure(manifest.version === 1 && Array.isArray(manifest.files), '无法识别发行清单。');
  const files = manifest.files.filter(f => mode === 'all' || f.group === mode || f.group === 'docs');
  ensure(files.some(f => f.group !== 'docs'), '找不到所选交付内容。');
  const tmp = fs.mkdtempSync(path.join(path.dirname(output),'.ora-restore-'));
  try {
    for (const f of files) {
      ensure(/^(?:build\/)?[a-z0-9][a-z0-9._-]*$/i.test(f.name), '不安全的输出路径。');
      const dst = path.join(tmp,f.name);
      fs.mkdirSync(path.dirname(dst),{recursive:true,mode:0o700});
      const fd = fs.openSync(dst,'wx',0o600);
      const digest = createHash('sha256');
      try {
        for (const part of f.parts) {
          const b = open(part);
          fs.writeFileSync(fd,b);
          digest.update(b);
        }
      } finally { fs.closeSync(fd); }
      ensure(fs.statSync(dst).size === f.size && digest.digest('hex') === f.sha256, '还原校验失败 ' + f.name);
      console.log('OK  ' + f.name);
    }
    ensure(!fs.existsSync(output), '输出目录被占用。');
    fs.renameSync(tmp,output);
  } finally {
    if (fs.existsSync(tmp)) fs.rmSync(tmp,{recursive:true,force:true});
  }
  console.log('还原完成  ' + output);
}
try { run(); } catch (e) { console.error(e.message); process.exitCode=1; }
