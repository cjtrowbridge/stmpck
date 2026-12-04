import hashlib
import io
from pathlib import Path
import sys
import unittest
from unittest.mock import patch

import build
import release


class PublicationTests(unittest.TestCase):
    def test_prior_apk_must_accept_candidate(self):
        old = ("stmpck", 11)
        for candidate in [("stmpck", 11), ("stmpck", 9), ("other", 12)]:
            with self.subTest(candidate=candidate), self.assertRaises(ValueError):
                release.check_upgrade(old, candidate)
        release.check_upgrade(old, ("stmpck", 12))

    def test_no_publication_on_failed_build(self):
        t = build.Target("android", "arm64", "android-arm64", ".apk", "latest.apk")
        with (patch.object(sys, "argv", ["build.py", "--publish"]),
              patch.object(release, "prepare"), patch.object(release, "publish") as publish,
              patch.object(build.previews, "validate"), patch.object(build.signal, "signal"),
              patch.object(build, "build_target_matrix", return_value=[t]),
              patch.object(build, "_print_feasibility_report"), patch.object(build, "_run_build"),
              patch.object(build, "_persist_report", return_value=Path("report.json"))):
            self.assertEqual(build.main(), 1)
            publish.assert_not_called()

    def test_remote_mismatch_cannot_succeed(self):
        expected = hashlib.sha256(b"new").hexdigest()
        with (patch.object(release.time, "sleep"), patch("builtins.print"),
              patch.object(release, "urlopen", side_effect=lambda *a, **kw: io.BytesIO(b"old")),
              self.assertRaises(ValueError)):
            release.verify_download(release.APK, expected)

    def test_wrong_push_destination_stops_before_fetch(self):
        with patch.object(release, "git", side_effect=["main", "another-repository"]) as git:
            with self.assertRaises(ValueError):
                release.prepare()
            self.assertEqual(git.call_count, 2)
