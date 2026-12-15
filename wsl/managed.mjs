// Real plugin, simulated ACP child. The child never launches a CLI.
import assert from "node:assert/strict";
import { Buffer } from "node:buffer";
import path from "node:path";
const root = Deno.cwd(),
  data = path.join(root, "data"),
  managed = path.join(data, "managed-cac");
const personal = path.join(root, ".cac", "settings.json"),
  local = path.join(managed, "settings.local.json");
const fixture = JSON.stringify({ enterprise: { apiKey: "fixture-only" } });
const origin = "http://127.0.0.1:25430";
let phase = "BRIDGE", child;
const timeout = setTimeout(() => {
  console.log(phase, "FAIL TIMEOUT");
  try {
    child.kill();
  } catch {}
  Deno.exit(1);
}, 30000);
try {
  const policy = await (await fetch(origin + "/v1/routing-policy")).json();
  assert.equal(policy.privateUpstreamUrl, origin);
  assert.equal(policy.target, "private");
  assert.equal(policy.privateModelId, "p3-local");
  assert.equal(policy.fallbackModelId, "p3-company");
  console.log("BRIDGE PASS");
  phase = "PLUGIN";
  Deno.mkdirSync(path.dirname(personal));
  Deno.mkdirSync(managed, { recursive: true });
  Deno.writeTextFileSync(personal, fixture);
  Deno.writeTextFileSync(local, "{}");
  child = new Deno.Command(Deno.execPath(), {
    clearEnv: true,
    env: {
      HOME: root,
      USERPROFILE: root,
      ORA_PLUGIN_DATA_DIR: data,
      ORA_CODEAGENT_POLICY_URL: origin,
      DENO_DIR: path.join(root, "deno"),
      DENO_NO_UPDATE_CHECK: "1",
      SystemRoot: Deno.env.get("SystemRoot"),
    },
    args: [
      "run",
      "--no-config",
      "--no-prompt",
      "--cached-only",
      "--allow-env",
      "--allow-read=.",
      "--allow-write=.",
      "--allow-net=127.0.0.1",
      "main.js",
    ],
    stdin: "piped",
    stdout: "piped",
    stderr: "null",
  }).spawn();
  const writer = child.stdin.getWriter();
  const send = async (o) => {
    const b = Buffer.from(JSON.stringify({ jsonrpc: "2.0", ...o })),
      h = Buffer.alloc(5);
    h.writeUInt32BE(b.length + 1);
    h[4] = 1;
    await writer.write(Buffer.concat([h, b]));
  };
  const acp = (id, method, params) =>
    send({
      method: "agent/acp",
      params: { jsonrpc: "2.0", id, method, params },
    });
  const stdout = (o) =>
    send({
      method: "ora/childprocess/stdout",
      params: {
        processId: "1",
        bytesBase64: Buffer.from(
          JSON.stringify({ jsonrpc: "2.0", ...o }) + "\n",
        ).toString("base64"),
      },
    });
  let buf = Buffer.alloc(0), proxy, done = false, calls = 0;
  const sessionId = crypto.randomUUID(),
    model = "config/private-managed",
    other = "w3/p3-company";
  async function dispatch({ id, method, params: p, error }) {
    if (method === "ora/register") {
      return send({
        id: 1,
        method: "agent/start",
        params: { cwd: root, hostVersion: "0.8.0" },
      });
    }
    if (method === "ora/childprocess/spawn") {
      assert.equal(path.resolve(p.env.CODEAGENT3_CONFIG_DIR), managed);
      assert.equal(Deno.readTextFileSync(personal), fixture);
      assert.throws(() => Deno.statSync(local), Deno.errors.NotFound);
      const e =
        JSON.parse(Deno.readTextFileSync(path.join(managed, "settings.json")))
          .enterprise;
      assert.match(e.apiBaseUrl, /^http:\/\/127\.0\.0\.1:\d+\/v1\/?$/);
      proxy = e.apiBaseUrl.replace(/\/$/, "");
      console.log(
        "GUARD PASS isolated=1 fixture_copy=" +
          Number(e.apiKey === "fixture-only"),
      );
      return send({ id, result: { processId: "1", pid: 1234 } });
    }
    if (method === "ora/childprocess/write") {
      await send({ id, result: {} });
      const q = JSON.parse(Buffer.from(p.bytesBase64, "base64").toString());
      if (q.id == null) return;
      let result;
      if (q.method === "initialize") {
        result = { protocolVersion: 1, agentCapabilities: {}, authMethods: [] };
      } else if (q.method === "session/new") {
        result = {
          sessionId,
          models: {
            currentModelId: model,
            availableModels: [model, other].map((modelId) => ({
              name: modelId,
              modelId,
            })),
          },
          configOptions: [{
            id: "model",
            name: "Model",
            category: "model",
            type: "select",
            currentValue: model,
            options: [model, other].map((value) => ({ value, name: value })),
          }],
        };
      } else if (q.method === "session/prompt") {
        assert.equal(++calls, 1);
        const r = await fetch(proxy + "/chat/completions", {
          method: "POST",
          headers: {
            "content-type": "application/json",
            authorization: "Bearer fixture-only",
          },
          body: JSON.stringify({
            model: "private-managed",
            stream: true,
            messages: [{ role: "user", content: "OK" }],
          }),
        });
        assert.equal(r.status, 200);
        const s = await r.text();
        assert(s.includes("[DONE]"));
        const chunks = s.split("\n").filter((x) =>
          x.startsWith("data:") && !x.includes("[DONE]")
        ).map((x) => JSON.parse(x.slice(5)));
        assert.equal(chunks[0].choices[0].delta.content, "OK");
        const u = chunks.at(-1).usage;
        assert.equal(u.total_tokens, 17);
        await stdout({
          method: "session/update",
          params: {
            sessionId,
            update: {
              sessionUpdate: "agent_message_chunk",
              content: { type: "text", text: "OK" },
            },
          },
        });
        result = {
          stopReason: "end_turn",
          usage: {
            inputTokens: u.prompt_tokens,
            outputTokens: u.completion_tokens,
            totalTokens: u.total_tokens,
          },
        };
      } else throw Error("unexpected child call");
      return stdout({ id: q.id, result });
    }
    if (method?.startsWith("ora/childprocess/")) {
      return send({ id, result: {} });
    }
    if (id === 1) {
      assert(!error && proxy);
      return acp(10, "initialize", {
        protocolVersion: 1,
        clientCapabilities: {},
      });
    }
    if (method === "agent/acp") {
      if (p.id === 10) {
        assert(!p.error);
        return acp(11, "session/new", { cwd: root, mcpServers: [] });
      }
      if (p.id === 11) {
        assert.equal(p.result.models.currentModelId, "dept/managed-auto");
        console.log("PLUGIN PASS");
        phase = "LOCK";
        return acp(12, "session/set_model", { sessionId, modelId: other });
      }
      if (p.id === 12) {
        assert(p.error);
        return acp(13, "session/set_config_option", {
          sessionId,
          configId: "model",
          value: other,
        });
      }
      if (p.id === 13) {
        assert(p.error);
        console.log("LOCK PASS rejected=2");
        phase = "PROXY";
        return acp(14, "session/prompt", {
          sessionId,
          prompt: [{ type: "text", text: "OK" }],
        });
      }
      if (p.id === 14) {
        assert.equal(calls, 1);
        assert.equal(p.result.stopReason, "end_turn");
        console.log("PROXY PASS requests=1 tokens=17");
        phase = "SHUTDOWN";
        await new Promise((r) => setTimeout(r, 1500));
        return send({ id: 2, method: "agent/stop", params: {} });
      }
    }
    if (id === 2) {
      assert(!error);
      done = true;
      await writer.close();
    }
  }
  for await (const chunk of child.stdout) {
    buf = Buffer.concat([buf, chunk]);
    while (buf.length >= 5 && buf.length >= 4 + buf.readUInt32BE()) {
      const end = 4 + buf.readUInt32BE();
      const v = JSON.parse(buf.subarray(5, end).toString());
      buf = buf.subarray(end);
      await dispatch(v);
    }
  }
  assert(done);
  await child.status;
} catch {
  console.log(phase, "FAIL");
  try {
    child.kill();
  } catch {}
  Deno.exitCode = 1;
} finally {
  clearTimeout(timeout);
}
