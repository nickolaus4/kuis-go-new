// Butuh data `manage seed load`; API dijalankan dengan AUTH_RATE_LIMIT_PER_MINUTE besar.
import { check, sleep } from "k6";
import http from "k6/http";

const BASE = (__ENV.BASE_URL || "http://localhost:8080") + "/api/v1";
const ORIGIN = __ENV.ORIGIN || "http://localhost:3000";

export const options = {
  // Cookie sesi dipertahankan antar iterasi: login cukup sekali per VU.
  noCookiesReset: true,
  vus: 50,
  duration: "2m",
  thresholds: { http_req_duration: ["p(95)<300"], http_req_failed: ["rate<0.01"] },
};

const params = { headers: { "Content-Type": "application/json", Origin: ORIGIN } };
const send = (method, path, body) =>
  http.request(method, BASE + path, body ? JSON.stringify(body) : null, params);

let grade;

export default function () {
  if (!grade) {
    const res = send("POST", "/auth/login", {
      email: `load-${__VU}@mathsmp.test`,
      password: "SiswaLoad123",
    });
    check(res, { login: (r) => r.status === 200 });
    grade = res.json("data.user.grade_level");
  }

  const chapters = send("GET", `/grades/${grade}/chapters`)
    .json("data")
    .filter((c) => c.title.startsWith("Bab Load"));
  const chapter = chapters[Math.floor(Math.random() * chapters.length)];
  const subs = send("GET", `/chapters/${chapter.id}`).json("data.subchapters");

  const started = send("POST", "/attempts", {
    subchapter_id: subs[0].id,
    difficulty_mode: "MIXED",
    question_count: 5,
  });
  check(started, { mulai: (r) => r.status === 201 });
  const attempt = started.json("data");
  for (const q of attempt.questions) {
    send("PUT", `/attempts/${attempt.id}/answers/${q.id}`, {
      selected_option_id: q.options[0].id,
    });
    sleep(0.5);
  }
  check(send("POST", `/attempts/${attempt.id}/submit`), { submit: (r) => r.status === 200 });
  sleep(1);
}
