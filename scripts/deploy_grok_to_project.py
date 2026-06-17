#!/usr/bin/env python3
"""
Deploy orchestrator .grok skills, prompts, agents, and root chains to a target project.

Tracks per-file state in <target>/.grok/deploy-state.json. Files customized on the
target are never silently overwritten — prompts for overwrite | skip | merge.

Creates pre-deploy backups in <target>/.grok/deploy-backups/<id>/ for rollback.
"""

from __future__ import annotations

import argparse
import hashlib
import json
import shutil
import sys
from datetime import datetime, timezone
from pathlib import Path

try:
    import yaml
except ImportError:
    yaml = None  # type: ignore

ROOT = Path(__file__).resolve().parents[1]
BUNDLE_PATH = ROOT / "scripts" / "deploy-bundle.yaml"
STATE_NAME = "deploy-state.json"
REPORT_DIR_NAME = "deploy-reports"
BACKUP_DIR_NAME = "deploy-backups"
MANIFEST_NAME = "manifest.json"


def sha256_file(path: Path) -> str:
    h = hashlib.sha256()
    with path.open("rb") as f:
        for chunk in iter(lambda: f.read(65536), b""):
            h.update(chunk)
    return h.hexdigest()


def load_bundle() -> dict:
    if yaml is None:
        sys.exit("PyYAML required: pip install pyyaml")
    return yaml.safe_load(BUNDLE_PATH.read_text(encoding="utf-8"))


def resolve_selections(bundle: dict, selections_arg: str | None) -> list[str]:
    available = set(bundle.get("selections", {}).keys())
    if not available:
        # Legacy v1 bundle fallback
        return ["legacy"]

    if selections_arg is None:
        return list(bundle.get("default_selections", sorted(available)))

    raw = selections_arg.strip().lower()
    if raw == "all":
        return sorted(available)

    names = [s.strip() for s in selections_arg.split(",") if s.strip()]
    unknown = [n for n in names if n not in available]
    if unknown:
        opts = ", ".join(sorted(available))
        sys.exit(f"Unknown selection(s): {', '.join(unknown)}. Available: {opts}, all")
    return names


def collect_paths_from_spec(spec: dict) -> list[Path]:
    paths: list[Path] = []
    for rel in spec.get("files", []):
        p = ROOT / rel
        if p.exists():
            paths.append(p)
    for rel in spec.get("directories", []):
        base = ROOT / rel
        if not base.exists():
            continue
        for f in sorted(base.rglob("*")):
            if f.is_file() and not _skip_hidden_segment(f, rel):
                paths.append(f)
    return paths


def _skip_hidden_segment(path: Path, root_rel: str) -> bool:
    """Skip dotfiles except under known trees (.grok, .claude, .copilot, .github)."""
    rel = str(path.relative_to(ROOT)).replace("\\", "/")
    parts = rel.split("/")
    if parts[0] in {".grok", ".claude", ".copilot", ".github"}:
        return False
    return any(part.startswith(".") for part in parts[1:])


def collect_source_files(bundle: dict, selections: list[str]) -> list[Path]:
    if "legacy" in selections:
        return _collect_legacy(bundle)

    paths: list[Path] = []
    for name in selections:
        spec = bundle.get("selections", {}).get(name, {})
        paths.extend(collect_paths_from_spec(spec))

    seen: set[Path] = set()
    out: list[Path] = []
    for p in paths:
        rp = p.resolve()
        if rp not in seen:
            seen.add(rp)
            out.append(p)
    return sorted(out, key=lambda p: str(p.relative_to(ROOT)))


def _collect_legacy(bundle: dict) -> list[Path]:
    spec = {
        "files": bundle.get("files", []),
        "directories": bundle.get("directories", []),
    }
    paths = collect_paths_from_spec(spec)
    seen: set[Path] = set()
    out: list[Path] = []
    for p in paths:
        rp = p.resolve()
        if rp not in seen:
            seen.add(rp)
            out.append(p)
    return out


def rel_from_root(path: Path) -> str:
    return str(path.relative_to(ROOT)).replace("\\", "/")


def load_state(target: Path) -> dict:
    state_path = target / ".grok" / STATE_NAME
    if state_path.exists():
        return json.loads(state_path.read_text(encoding="utf-8"))
    return {
        "source_label": "",
        "source_commit": "",
        "last_deploy": None,
        "files": {},
    }


def save_state(target: Path, state: dict) -> None:
    grok = target / ".grok"
    grok.mkdir(parents=True, exist_ok=True)
    (grok / STATE_NAME).write_text(json.dumps(state, indent=2) + "\n", encoding="utf-8")


def git_commit_short(path: Path) -> str:
    import subprocess

    try:
        r = subprocess.run(
            ["git", "-C", str(path), "rev-parse", "--short", "HEAD"],
            capture_output=True,
            text=True,
            check=True,
        )
        return r.stdout.strip()
    except (subprocess.CalledProcessError, FileNotFoundError):
        return "unknown"


def is_never_deploy(rel: str, bundle: dict) -> bool:
    for prefix in bundle.get("never_deploy", []):
        if rel == prefix or rel.startswith(prefix + "/"):
            return True
    return False


def is_customized(state: dict, rel: str, target_file: Path) -> bool:
    entry = state.get("files", {}).get(rel)
    if not entry:
        return False
    if entry.get("customized"):
        return True
    deployed = entry.get("deployed_sha256")
    if not deployed or not target_file.exists():
        return False
    return sha256_file(target_file) != deployed


def merge_contents(local: str, template: str, rel: str) -> str:
    return (
        f"# MERGE CONFLICT — resolve manually then remove markers\n"
        f"# File: {rel}\n\n"
        f"<<<<<<< project (local)\n{local.rstrip()}\n=======\n"
        f"{template.rstrip()}\n>>>>>>> orchestrator (template)\n"
    )


def prompt_action(rel: str, default: str) -> str:
    opts = "[o]verwrite  [s]kip  [m]erge  [d]iff"
    if default:
        print(f"  Default: {default}")
    while True:
        choice = input(f"  {opts} > ").strip().lower() or default
        if choice in {"o", "overwrite"}:
            return "overwrite"
        if choice in {"s", "skip", ""} and not default:
            return "skip"
        if choice in {"s", "skip"}:
            return "skip"
        if choice in {"m", "merge"}:
            return "merge"
        if choice in {"d", "diff"}:
            return "diff"
        print("  Invalid choice.")


def show_diff(local: str, template: str, rel: str) -> None:
    import difflib

    diff = difflib.unified_diff(
        local.splitlines(keepends=True),
        template.splitlines(keepends=True),
        fromfile=f"{rel} (project)",
        tofile=f"{rel} (template)",
    )
    sys.stdout.writelines(diff)


class BackupSession:
    """Pre-deploy snapshot for rollback."""

    def __init__(self, target: Path, *, backup_id: str, selections: list[str], source_commit: str):
        self.target = target
        self.backup_id = backup_id
        self.backup_root = target / ".grok" / BACKUP_DIR_NAME / backup_id
        self.manifest: dict = {
            "backup_id": backup_id,
            "timestamp": datetime.now(timezone.utc).isoformat(),
            "source": str(ROOT),
            "source_commit": source_commit,
            "selections": selections,
            "files": {},
        }
        self._seen: set[str] = set()

    def ensure(self, rel: str) -> None:
        if rel in self._seen:
            return
        self._seen.add(rel)
        tgt_file = self.target / rel
        entry: dict = {"rel": rel}
        if tgt_file.exists():
            dest = self.backup_root / rel
            dest.parent.mkdir(parents=True, exist_ok=True)
            shutil.copy2(tgt_file, dest)
            entry["type"] = "existing"
            entry["sha256"] = sha256_file(tgt_file)
        else:
            entry["type"] = "missing"
        self.manifest["files"][rel] = entry

    def mark_created(self, rel: str) -> None:
        entry = self.manifest["files"].setdefault(rel, {"rel": rel, "type": "missing"})
        entry["created_during_deploy"] = True

    def finalize(self, state: dict) -> None:
        self.backup_root.mkdir(parents=True, exist_ok=True)
        state_path = self.target / ".grok" / STATE_NAME
        if state_path.exists():
            shutil.copy2(state_path, self.backup_root / STATE_NAME)
        (self.backup_root / MANIFEST_NAME).write_text(
            json.dumps(self.manifest, indent=2) + "\n", encoding="utf-8"
        )


def list_backups(target: Path) -> list[Path]:
    root = target / ".grok" / BACKUP_DIR_NAME
    if not root.exists():
        return []
    backups = []
    for d in sorted(root.iterdir()):
        if d.is_dir() and (d / MANIFEST_NAME).exists():
            backups.append(d)
    return backups


def cmd_list_backups(target: Path) -> int:
    backups = list_backups(target)
    if not backups:
        print(f"No backups in {target / '.grok' / BACKUP_DIR_NAME}")
        return 0
    print(f"Backups for {target}:")
    for d in backups:
        manifest = json.loads((d / MANIFEST_NAME).read_text(encoding="utf-8"))
        n_files = len(manifest.get("files", {}))
        selections = ",".join(manifest.get("selections", []))
        print(
            f"  {manifest.get('backup_id', d.name)}  "
            f"files={n_files}  selections={selections}  "
            f"commit={manifest.get('source_commit', '?')}"
        )
    print(f"\nRollback latest: python3 scripts/deploy_grok_to_project.py {target} --rollback")
    print(f"Rollback specific: python3 scripts/deploy_grok_to_project.py {target} --rollback --backup-id <id>")
    return 0


def cmd_list_selections(bundle: dict) -> int:
    selections = bundle.get("selections", {})
    defaults = bundle.get("default_selections", [])
    print("Available selections (--selections name,name or all):")
    for name in sorted(selections):
        spec = selections[name]
        desc = spec.get("description", "")
        default = " [default]" if name in defaults else ""
        print(f"  {name}{default}: {desc}")
    return 0


def cmd_rollback(target: Path, backup_id: str | None, *, dry_run: bool) -> int:
    backups = list_backups(target)
    if not backups:
        print(f"ERROR: no backups found in {target / '.grok' / BACKUP_DIR_NAME}", file=sys.stderr)
        return 1

    if backup_id:
        backup_dir = target / ".grok" / BACKUP_DIR_NAME / backup_id
        if not (backup_dir / MANIFEST_NAME).exists():
            print(f"ERROR: backup not found: {backup_id}", file=sys.stderr)
            return 1
    else:
        backup_dir = backups[-1]
        backup_id = backup_dir.name

    manifest = json.loads((backup_dir / MANIFEST_NAME).read_text(encoding="utf-8"))
    print(f"Rollback target: {target}")
    print(f"Backup: {backup_id} ({manifest.get('timestamp', '')})")
    print(f"Selections: {','.join(manifest.get('selections', []))}")
    print("---")

    restored = 0
    removed = 0
    for rel, info in sorted(manifest.get("files", {}).items()):
        tgt = target / rel
        if info.get("created_during_deploy"):
            if tgt.exists():
                print(f"REMOVE {rel} (created during deploy)")
                if not dry_run:
                    tgt.unlink()
                removed += 1
            continue
        if info.get("type") == "existing":
            src = backup_dir / rel
            if src.exists():
                print(f"RESTORE {rel}")
                if not dry_run:
                    tgt.parent.mkdir(parents=True, exist_ok=True)
                    shutil.copy2(src, tgt)
                restored += 1

    state_backup = backup_dir / STATE_NAME
    if state_backup.exists():
        print(f"RESTORE {'.grok/' + STATE_NAME}")
        if not dry_run:
            save_state(target, json.loads(state_backup.read_text(encoding="utf-8")))

    print("---")
    print(f"Done: restored={restored} removed={removed}" + (" (dry-run)" if dry_run else ""))
    if not dry_run:
        print("Next: cd target && python3 scripts/sync_grok_to_github_claude.py")
    return 0


def deploy_file(
    rel: str,
    src: Path,
    target: Path,
    state: dict,
    *,
    dry_run: bool,
    default_action: str,
    interactive: bool,
    stats: dict,
    backup: BackupSession | None,
) -> None:
    tgt_file = target / rel
    src_hash = sha256_file(src)
    template_text = src.read_text(encoding="utf-8")

    def maybe_backup() -> None:
        if backup and not dry_run:
            backup.ensure(rel)

    if not tgt_file.exists():
        stats["new"] += 1
        print(f"NEW  {rel}")
        if not dry_run:
            maybe_backup()
            tgt_file.parent.mkdir(parents=True, exist_ok=True)
            shutil.copy2(src, tgt_file)
            if backup:
                backup.mark_created(rel)
            state.setdefault("files", {})[rel] = {
                "template_sha256": src_hash,
                "deployed_sha256": src_hash,
                "customized": False,
                "last_action": "new",
            }
        return

    entry = state.get("files", {}).get(rel)
    tgt_hash = sha256_file(tgt_file)
    first_seen_conflict = entry is None and tgt_hash != src_hash

    if first_seen_conflict or is_customized(state, rel, tgt_file):
        local_text = tgt_file.read_text(encoding="utf-8")
        local_hash = tgt_hash
        if local_hash == src_hash:
            stats["unchanged"] += 1
            print(f"OK   {rel} (customized flag but matches template)")
            if not dry_run:
                state["files"][rel]["customized"] = False
                state["files"][rel]["template_sha256"] = src_hash
                state["files"][rel]["deployed_sha256"] = src_hash
            return

        stats["conflict"] += 1
        reason = "no prior deploy-state" if first_seen_conflict else "project-customized"
        print(f"CONFLICT {rel} ({reason})")
        action = default_action
        if interactive and not dry_run:
            while True:
                action = prompt_action(rel, default_action)
                if action == "diff":
                    show_diff(local_text, template_text, rel)
                    action = prompt_action(rel, default_action)
                else:
                    break
        elif dry_run:
            action = "skip"
            print(f"  dry-run: would prompt ({default_action} default)")

        if action == "skip":
            stats["skipped"] += 1
            if not dry_run:
                state["files"].setdefault(rel, {})["customized"] = True
            return

        if action == "merge":
            stats["merged"] += 1
            merged = merge_contents(local_text, template_text, rel)
            merge_path = tgt_file.with_suffix(tgt_file.suffix + ".merged")
            print(f"  merge → {merge_path.relative_to(target)}")
            if not dry_run:
                maybe_backup()
                merge_path.write_text(merged, encoding="utf-8")
                state["files"][rel] = {
                    "template_sha256": src_hash,
                    "deployed_sha256": local_hash,
                    "customized": True,
                    "last_action": "merge",
                    "merge_artifact": str(merge_path.relative_to(target)),
                }
            return

        stats["overwritten"] += 1
        print(f"  overwrite {rel}")
        if not dry_run:
            maybe_backup()
            shutil.copy2(src, tgt_file)
            state["files"][rel] = {
                "template_sha256": src_hash,
                "deployed_sha256": src_hash,
                "customized": False,
                "last_action": "overwrite",
            }
        return

    if tgt_hash == src_hash:
        stats["unchanged"] += 1
        return

    stats["updated"] += 1
    print(f"UPDATE {rel}")
    if not dry_run:
        maybe_backup()
        shutil.copy2(src, tgt_file)
        state["files"][rel] = {
            "template_sha256": src_hash,
            "deployed_sha256": src_hash,
            "customized": False,
            "last_action": "update",
        }


def scaffold_missing(target: Path, bundle: dict, dry_run: bool) -> None:
    for rel in bundle.get("scaffold_if_missing", []):
        p = target / rel
        if p.exists():
            continue
        print(f"SCAFFOLD {rel}")
        if not dry_run:
            p.parent.mkdir(parents=True, exist_ok=True)
            p.touch()


def write_report(target: Path, stats: dict, state: dict, dry_run: bool, *, backup_id: str | None, selections: list[str]) -> Path:
    report_dir = target / ".grok" / REPORT_DIR_NAME
    report_dir.mkdir(parents=True, exist_ok=True)
    ts = datetime.now(timezone.utc).strftime("%Y-%m-%dT%H%M%SZ")
    report_path = report_dir / f"{ts}-deploy.json"
    payload = {
        "dry_run": dry_run,
        "source": str(ROOT),
        "target": str(target),
        "selections": selections,
        "backup_id": backup_id,
        "stats": stats,
        "source_commit": state.get("source_commit"),
        "timestamp": ts,
    }
    if not dry_run:
        report_path.write_text(json.dumps(payload, indent=2) + "\n", encoding="utf-8")
    return report_path


def main() -> int:
    parser = argparse.ArgumentParser(description="Deploy orchestrator .grok bundle to a target project")
    parser.add_argument("target", type=Path, nargs="?", help="Target project root (absolute path recommended)")
    parser.add_argument("--dry-run", action="store_true", help="Show actions without writing")
    parser.add_argument(
        "--default-action",
        choices=["skip", "overwrite", "merge"],
        default="skip",
        help="Default for customized files when non-interactive (default: skip)",
    )
    parser.add_argument(
        "--non-interactive",
        action="store_true",
        help="Never prompt; use --default-action (default: skip)",
    )
    parser.add_argument("--yes", action="store_true", help="Overwrite all conflicts without prompting")
    parser.add_argument(
        "--selections",
        metavar="NAMES",
        help="Comma-separated bundle selections (grok,chains,loops,scripts,claude,copilot,github) or 'all'",
    )
    parser.add_argument(
        "--list-selections",
        action="store_true",
        help="List available bundle selections and exit",
    )
    parser.add_argument(
        "--rollback",
        action="store_true",
        help="Restore target from latest deploy backup (or --backup-id)",
    )
    parser.add_argument(
        "--backup-id",
        metavar="ID",
        help="Specific backup timestamp for --rollback (e.g. 2026-06-17T143022Z)",
    )
    parser.add_argument(
        "--list-backups",
        action="store_true",
        help="List deploy backups on target and exit",
    )
    parser.add_argument(
        "--no-backup",
        action="store_true",
        help="Skip pre-deploy backup (not recommended)",
    )
    args = parser.parse_args()

    bundle = load_bundle()

    if args.list_selections:
        return cmd_list_selections(bundle)

    if not args.target:
        parser.error("target is required unless using --list-selections")

    target = args.target.resolve()
    if not target.is_dir():
        print(f"ERROR: target not a directory: {target}", file=sys.stderr)
        return 1

    if args.list_backups:
        return cmd_list_backups(target)

    if args.rollback:
        if target == ROOT.resolve():
            print("ERROR: cannot rollback the orchestrator source repo", file=sys.stderr)
            return 1
        return cmd_rollback(target, args.backup_id, dry_run=args.dry_run)

    if target == ROOT.resolve():
        print("ERROR: target cannot be the orchestrator source repo itself", file=sys.stderr)
        return 1

    selections = resolve_selections(bundle, args.selections)
    state = load_state(target)
    state["source_label"] = bundle.get("source_label", "orchestrator")
    state["source_commit"] = git_commit_short(ROOT)
    state["last_deploy"] = datetime.now(timezone.utc).isoformat()

    interactive = not args.non_interactive and not args.yes and sys.stdin.isatty()
    default_action = "overwrite" if args.yes else args.default_action

    stats = {
        "new": 0,
        "updated": 0,
        "unchanged": 0,
        "conflict": 0,
        "skipped": 0,
        "overwritten": 0,
        "merged": 0,
    }

    backup_id: str | None = None
    backup_session: BackupSession | None = None
    if not args.dry_run and not args.no_backup:
        backup_id = datetime.now(timezone.utc).strftime("%Y-%m-%dT%H%M%SZ")
        backup_session = BackupSession(
            target,
            backup_id=backup_id,
            selections=selections,
            source_commit=state["source_commit"],
        )

    print(f"Source: {ROOT}")
    print(f"Target: {target}")
    print(f"Selections: {','.join(selections)}")
    print(f"Mode: {'dry-run' if args.dry_run else 'deploy'} | interactive={interactive}")
    if backup_id:
        print(f"Backup: {target / '.grok' / BACKUP_DIR_NAME / backup_id}")
    print("---")

    for src in collect_source_files(bundle, selections):
        rel = rel_from_root(src)
        if is_never_deploy(rel, bundle):
            continue
        deploy_file(
            rel,
            src,
            target,
            state,
            dry_run=args.dry_run,
            default_action=default_action,
            interactive=interactive,
            stats=stats,
            backup=backup_session,
        )

    scaffold_missing(target, bundle, args.dry_run)

    if not args.dry_run:
        if backup_session:
            backup_session.finalize(state)
        save_state(target, state)

    report = write_report(target, stats, state, args.dry_run, backup_id=backup_id, selections=selections)
    print("---")
    print(
        f"Done: new={stats['new']} updated={stats['updated']} unchanged={stats['unchanged']} "
        f"conflicts={stats['conflict']} skipped={stats['skipped']} "
        f"overwritten={stats['overwritten']} merged={stats['merged']}"
    )
    if not args.dry_run:
        print(f"State: {target / '.grok' / STATE_NAME}")
        print(f"Report: {report}")
        if backup_id:
            print(f"Rollback: python3 scripts/deploy_grok_to_project.py {target} --rollback --backup-id {backup_id}")
        print("Next: cd target && python3 scripts/sync_grok_to_github_claude.py")
    return 0


if __name__ == "__main__":
    sys.exit(main())