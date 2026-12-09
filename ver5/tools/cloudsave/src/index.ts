export interface Env {
  SAVES_DB: D1Database;
  GOOGLE_CLIENT_IDS?: string;
  ALLOW_DEV_AUTH?: string;
  DEV_AUTH_TOKEN?: string;
}

interface SaveRow {
  key: string;
  size: number;
  sha256: string;
  uploaded: string;
}

const MAX_SAVE_BYTES = 8 * 1024 * 1024; // 8 MiB safety cap per save blob
const KEY_RE = /^[a-zA-Z0-9._-]{1,64}$/;

function json(data: unknown, status = 200): Response {
  return new Response(JSON.stringify(data), {
    status,
    headers: { "content-type": "application/json; charset=utf-8" },
  });
}

async function authenticate(req: Request, env: Env): Promise<string | null> {
  const auth = req.headers.get("authorization") ?? "";
  if (!auth.startsWith("Bearer ")) return null;
  const token = auth.slice(7).trim();
  if (!token) return null;

  if (env.ALLOW_DEV_AUTH === "true" && env.DEV_AUTH_TOKEN && token === env.DEV_AUTH_TOKEN) {
    const devUser = (req.headers.get("x-dev-user") ?? "default").replace(/[^a-zA-Z0-9_-]/g, "");
    return `dev:${devUser || "default"}`;
  }

  const verifyUrl = `https://oauth2.googleapis.com/tokeninfo?id_token=${encodeURIComponent(token)}`;
  const res = await fetch(verifyUrl);
  if (!res.ok) return null;

  const claims = (await res.json()) as { sub?: string; aud?: string; exp?: string };
  if (!claims.sub) return null;

  const allowed = (env.GOOGLE_CLIENT_IDS ?? "")
    .split(",")
    .map((s) => s.trim())
    .filter(Boolean);
  if (allowed.length > 0 && (!claims.aud || !allowed.includes(claims.aud))) {
    return null;
  }
  if (claims.exp && Number(claims.exp) * 1000 < Date.now()) {
    return null;
  }
  return `google:${claims.sub}`;
}

export default {
  async fetch(req: Request, env: Env): Promise<Response> {
    const url = new URL(req.url);
    if (url.pathname === "/health") {
      return json({ ok: true, backend: "d1" });
    }

    const uid = await authenticate(req, env);
    if (!uid) {
      return json({ error: "unauthorized" }, 401);
    }

    if (url.pathname === "/v1/saves" && req.method === "GET") {
      const { results } = await env.SAVES_DB.prepare(
        "SELECT key, size, sha256, uploaded FROM saves WHERE user_id = ?1"
      )
        .bind(uid)
        .all<SaveRow>();
      const saves = (results ?? []).map((r) => ({
        key: r.key,
        size: r.size,
        etag: r.sha256 || "",
        uploaded: r.uploaded,
        sha256: r.sha256 || "",
      }));
      return json({ saves });
    }

    if (url.pathname.startsWith("/v1/saves/")) {
      const key = decodeURIComponent(url.pathname.slice("/v1/saves/".length));
      if (!KEY_RE.test(key)) {
        return json({ error: "invalid key" }, 400);
      }

      if (req.method === "GET") {
        const row = await env.SAVES_DB.prepare(
          "SELECT data, sha256, uploaded FROM saves WHERE user_id = ?1 AND key = ?2"
        )
          .bind(uid, key)
          .first<{ data: ArrayBuffer | number[]; sha256: string; uploaded: string }>();
        if (!row) return json({ error: "not found" }, 404);
        const bytes = new Uint8Array(row.data);
        const headers = new Headers({
          "content-type": "application/gzip",
          "x-save-uploaded": row.uploaded,
        });
        if (row.sha256) headers.set("x-save-sha256", row.sha256);
        return new Response(bytes, { status: 200, headers });
      }

      if (req.method === "PUT") {
        const len = Number(req.headers.get("content-length") ?? "0");
        if (len > MAX_SAVE_BYTES) {
          return json({ error: "payload too large" }, 413);
        }
        const body = await req.arrayBuffer();
        if (body.byteLength === 0 || body.byteLength > MAX_SAVE_BYTES) {
          return json({ error: "invalid payload size" }, 400);
        }
        const sha256 = req.headers.get("x-save-sha256") ?? "";
        const uploaded = new Date().toISOString();
        await env.SAVES_DB.prepare(
          "INSERT INTO saves (user_id, key, data, size, sha256, uploaded) VALUES (?1, ?2, ?3, ?4, ?5, ?6) " +
            "ON CONFLICT(user_id, key) DO UPDATE SET data = excluded.data, size = excluded.size, sha256 = excluded.sha256, uploaded = excluded.uploaded"
        )
          .bind(uid, key, new Uint8Array(body), body.byteLength, sha256, uploaded)
          .run();
        return json({ key, size: body.byteLength, etag: sha256, uploaded });
      }

      if (req.method === "DELETE") {
        await env.SAVES_DB.prepare("DELETE FROM saves WHERE user_id = ?1 AND key = ?2")
          .bind(uid, key)
          .run();
        return json({ deleted: key });
      }
    }

    return json({ error: "not found" }, 404);
  },
};
