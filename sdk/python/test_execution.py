import unittest
from unittest.mock import patch

from osv_sandbox_client import (ConfigurationError, ProtocolError, Sandbox, Session,
                                SessionInfo, TransportError, UnsupportedCapability)
from test_client import FakeOpener, Reply, make_client, session_info


class ExecutionPauseTests(unittest.TestCase):
    def session(self, replies):
        opener = FakeOpener(replies)
        return Session(make_client(opener), SessionInfo.from_payload(session_info())), opener

    def test_pause_resume_and_paused_info_use_empty_actions_and_revision(self):
        paused = dict(session_info(), state="paused", lease_revision=2)
        running = dict(session_info(), lease_revision=3)
        session, opener = self.session([Reply(200, paused), Reply(200, paused), Reply(200, paused), Reply(200, running)])
        self.assertEqual(session.pause(request_timeout=2).lease_revision, 2)
        self.assertEqual(session.info().state, "paused")
        self.assertEqual(session.set_timeout(1000).state, "paused")
        self.assertEqual(session.resume().lease_revision, 3)
        self.assertEqual([r.get_method() for r, _ in opener.requests], ["POST", "GET", "POST", "POST"])
        self.assertTrue(opener.requests[0][0].full_url.endswith("/pause"))
        self.assertTrue(opener.requests[-1][0].full_url.endswith("/resume"))
        self.assertIsNone(opener.requests[0][0].data)
        self.assertIsNone(opener.requests[-1][0].data)
        self.assertEqual(opener.requests[0][1], 2)
        self.assertEqual(session.created.state, "running")

    def test_invalid_action_metadata_never_causes_retry(self):
        for change in ({"id": "c" * 24}, {"state": "running"}, {"backend": "firecracker-osv"},
                       {"artifact_manifest_sha256": "d" * 64}, {"lease_revision": None},
                       {"lease_revision": 0}, {"lease_revision": True}, {"lease_revision": 2**53}):
            session, opener = self.session([Reply(200, {**session_info(), "state": "paused", "lease_revision": 2, **change})])
            with self.subTest(change=change), self.assertRaises(ProtocolError):
                session.pause()
            self.assertEqual(len(opener.requests), 1)
        session, opener = self.session([Reply(200, {**session_info(), "state": "paused"})])
        with self.assertRaises(ProtocolError): session.pause()
        self.assertEqual(len(opener.requests), 1)

    def test_lost_reply_and_invalid_timeout_never_replay_or_invert(self):
        session, opener = self.session([])
        with patch.object(session._client, "_exchange", side_effect=TransportError("reply lost")) as exchange:
            with self.assertRaises(TransportError): session.pause()
            self.assertEqual(exchange.call_count, 1)
            self.assertTrue(exchange.call_args.args[1].endswith("/pause"))
        with self.assertRaises(ConfigurationError): session.resume(request_timeout=0)
        self.assertEqual(opener.requests, [])
        with self.assertRaises(UnsupportedCapability): Sandbox(session).pause()
