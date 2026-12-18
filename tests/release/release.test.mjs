import assert from "node:assert/strict";
import { execFileSync, spawnSync } from "node:child_process";
import { mkdtempSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import test from "node:test";

const render = (...values) => renderChart("charts/made-and-paid", ...values);

function renderChart(chart, ...values) {
  return spawnSync(
    "helm",
    [
      "template",
      "audit",
      chart,
      "--set",
      "appUrl=https://x.example.com,config.mailFromAddress=a@example.com",
      ...values.flatMap((value) => ["--set", value]),
    ],
    { encoding: "utf8" },
  );
}
function deployments(result) {
  return podsOf(result, "Deployment");
}

function podsOf(result, kind) {
  assert.equal(result.status, 0, result.stderr);
  return JSON.parse(
    execFileSync(
      "yq",
      ["eval-all", "-o=json", `[select(.kind == "${kind}") | .spec.template.spec]`, "-"],
      { input: result.stdout, encoding: "utf8" },
    ),
  );
}

test("all local file consumers share one persistent claim", () => {
  const pods = deployments(
    render("storage.driver=local", "persistence.enabled=true", "rustfs.enabled=false"),
  );
  const claims = pods
    .filter((p) => p.containers.some((c) => ["web", "worker", "scheduler"].includes(c.name)))
    .map((p) => p.volumes.find((v) => v.name === "files")?.persistentVolumeClaim?.claimName);
  assert.equal(claims.length, 3);
  assert.ok(claims[0]);
  assert.equal(new Set(claims).size, 1);
});

test("local files cannot be configured on isolated ephemeral volumes", () => {
  const result = render(
    "storage.driver=local",
    "persistence.enabled=false",
    "rustfs.enabled=false",
  );
  assert.equal(result.status, 1, "unsafe storage configuration was accepted");
  assert.match(result.stderr, /persistence/i);
});

for (const allowed of [true, false]) {
  test(
    allowed
      ? "bucket-only credentials can start web"
      : "denied bucket access stops with a diagnostic",
    () => {
      const pods = deployments(render("storage.driver=s3", "storage.s3.createBucket=true"));
      const init = pods
        .flatMap((p) => p.initContainers ?? [])
        .find((c) => c.name === "create-bucket");
      assert.deepEqual(init.command, ["sh", "-ec"]);
      const mock = `
 aws() {
   case "$*" in
     "s3api head-bucket --bucket audit") return ${allowed ? 0 : 1} ;;
     *) return 1 ;;
   esac
 }
 calls=0
 sleep() { calls=$((calls+1)); if [ "$calls" -gt 100 ]; then exit 90; fi; }
 `;
      const result = spawnSync("/bin/sh", ["-ec", mock + init.args[0]], {
        env: {
          PATH: "/nonexistent",
          S3_BUCKET: "audit",
          AWS_ENDPOINT_URL: "https://example.invalid",
        },
        encoding: "utf8",
        timeout: 2000,
      });
      assert.ifError(result.error);
      assert.notEqual(result.status, 90, "bucket initialization still retrying after 100 waits");
      if (allowed) assert.equal(result.status, 0, result.stderr);
      else {
        assert.ok(result.status > 0);
        assert.match(result.stderr, /bucket|access|denied/i);
      }
    },
  );
}

test("migration hooks can start before the application ConfigMap exists", () => {
  const [job] = podsOf(render(), "Job");
  const migrate = job.containers.find((container) => container.name === "migrate");
  assert.deepEqual(migrate.args, ["migrate", "--force"]);
  assert.equal(migrate.env.find((item) => item.name === "MCP_ENABLED")?.value, "false");
  assert.ok(migrate.envFrom.every((source) => source.secretRef));
});

test("the source chart and migration hook use the app version unless overridden", () => {
  const version = execFileSync("yq", [".appVersion", "charts/made-and-paid/Chart.yaml"], {
    encoding: "utf8",
  }).trim();
  for (const tag of [version, "sha-example"]) {
    const result = tag === version ? render() : render("image.tag=" + tag);
    const pods = [...deployments(result), ...podsOf(result, "Job")];
    const images = pods
      .flatMap((pod) => pod.containers)
      .filter((c) => ["web", "worker", "scheduler", "migrate"].includes(c.name));
    assert.deepEqual(new Set(images.map((c) => c.image.split(":").at(-1))), new Set([tag]));
  }
});

test("packaged charts pin the migration and app to the published build", (t) => {
  const dir = mkdtempSync(join(tmpdir(), "helm-release-"));
  t.after(() => rmSync(dir, { recursive: true, force: true }));
  const tag = "1.2.3";
  execFileSync("helm", [
    "package",
    "charts/made-and-paid",
    "--destination",
    dir,
    "--version",
    tag,
    "--app-version",
    tag,
  ]);
  const result = renderChart(
    join(dir, "made-and-paid-" + tag + ".tgz"),
    "image.repository=registry.example.com/app",
  );
  for (const kind of ["Deployment", "Job"]) {
    const images = podsOf(result, kind).flatMap((pod) => pod.containers.map((c) => c.image));
    assert.ok(images.includes("registry.example.com/app:" + tag));
  }
});
