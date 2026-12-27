#!/usr/bin/env python3
"""Pack the dcbuild platform npm packages and launcher from staged release archives."""

import argparse
import json
import shutil
import subprocess
import tarfile
import tempfile
from pathlib import Path

import manifest

ROOT = Path(__file__).resolve().parents[2]


def pack_npm(files_dir: Path, version: str, output_dir: Path) -> None:
    output_dir.mkdir(parents=True, exist_ok=True)
    with tempfile.TemporaryDirectory(prefix="dcbuild-npm-pack-") as scratch:
        work = Path(scratch)
        main = work / "dcbuild"
        main.mkdir(exist_ok=True)
        metadata = json.loads((ROOT / "npm/package.json").read_text())
        metadata["version"] = version
        metadata["optionalDependencies"] = {}

        for osname, _, suffix, nodearch in manifest.TARGETS:
            name = f"dcbuild-{osname}-{nodearch}"
            package = work / name
            (package / "bin").mkdir(parents=True, exist_ok=True)
            archive = files_dir / f"dcbuild_{version}_{osname}_{suffix}.tar.gz"
            with tarfile.open(archive) as stream:
                members = [
                    member for member in stream.getmembers() if member.name == "dcbuild"
                ]
                if len(members) != 1 or not members[0].isfile() or members[0].size == 0:
                    raise ValueError(
                        f"{archive} must contain exactly one regular dcbuild binary"
                    )
                with (
                    stream.extractfile(members[0]) as source,
                    (package / "bin/dcbuild").open("wb") as dest,
                ):
                    shutil.copyfileobj(source, dest)
            (package / "bin/dcbuild").chmod(0o755)

            scoped_name = f"@wyrd-company/{name}"
            platform_metadata = {
                key: metadata[key]
                for key in (
                    "description",
                    "homepage",
                    "repository",
                    "license",
                    "publishConfig",
                    "relationships",
                )
            }
            platform_metadata["license"] = manifest.PACKAGE["license"]
            platform_metadata.update(
                name=scoped_name,
                version=version,
                os=[osname],
                cpu=[nodearch],
                files=["bin/dcbuild", "LICENSE", "README.md"],
            )
            (package / "package.json").write_text(
                json.dumps(platform_metadata, indent=2) + "\n"
            )
            metadata["optionalDependencies"][scoped_name] = version
            for filename in ["LICENSE", "README.md"]:
                shutil.copyfile(ROOT / filename, package / filename)

        (main / "package.json").write_text(json.dumps(metadata, indent=2) + "\n")
        shutil.copytree(ROOT / "npm/bin", main / "bin", dirs_exist_ok=True)
        for filename in ["LICENSE", "README.md"]:
            shutil.copyfile(ROOT / filename, main / filename)
        for filename in ["LICENSE-APACHE-2.0", "NOTICE"]:
            shutil.copyfile(ROOT / "npm" / filename, main / filename)

        packages = [
            work / f"dcbuild-{osname}-{nodearch}"
            for osname, _, _, nodearch in manifest.TARGETS
        ] + [main]
        for package in packages:
            subprocess.run(
                [
                    "npm",
                    "pack",
                    str(package.resolve()),
                    "--ignore-scripts",
                    "--json",
                    "--userconfig=/dev/null",
                    "--pack-destination",
                    str(output_dir.resolve()),
                ],
                check=True,
            )


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--files-directory", type=Path, required=True)
    parser.add_argument("--version", required=True)
    parser.add_argument("--output-directory", type=Path, required=True)
    args = parser.parse_args()
    pack_npm(args.files_directory, args.version, args.output_directory)
