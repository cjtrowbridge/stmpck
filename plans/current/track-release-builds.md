# Track validated release builds

This plan owns **Track validated release builds in the source repository** under [Choose the first release target](../../ROADMAP.md#2-choose-the-first-release-target). Git originally ignored the whole release directory. Make the canonical binaries trackable, verify the current app and previews, then commit and push the verified Linux, WebAssembly, and Android artifacts.

Accept when the canonical build verifies all three outputs, the preview tests and gallery checks pass, and the remote branch contains the binaries and ignore policy. Ancillary build files stay local. The public Android update feed and store distribution have their own release workflows.

## Verification and remaining work

Built from app source at `a196e49` with Go 1.26.4 and `python3 scripts/build.py --verify`. Linux/amd64 used the locally installed X11 headers and libraries. All three outputs passed canonical verification, including the original Android signing identity. The preview asset tests passed for all 90 existing images. In Firefox, `python3 scripts/check_gallery.py --label tracked-releases --checks` passed. Visual review covered wireframe, still, default animated, and maximum intensity. The app and capture sources were unchanged since the previously reviewed [shared game surface](../past/shared-game-surface.md). Android was verified at packaging.

The remaining step is to push and verify the remote branch. GitHub reports the source repository is public, while the project documentation describes it as private.
