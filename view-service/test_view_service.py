import io
import json
import os
import tempfile
import threading
import unittest
from unittest import mock

import view_service as vs


class ViewStatePersistenceTest(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.old_file = vs.STATE_FILE
        vs.STATE_FILE = os.path.join(self.tmp.name, "state.json")
        with vs._state_lock:
            vs._sessions.clear()

    def tearDown(self):
        vs.STATE_FILE = self.old_file
        self.tmp.cleanup()

    def test_restart_reuses_registered_unlocked_viewer(self):
        with vs._state_lock:
            vs._sessions["zzc-public17-2642"] = {
                "viewer_id": "viewer-stable",
                "token": "unlock-token",
                "code": "8231",
                "can_write": True,
                "cost_total": 1.25,
                "cost_last": 0.1,
                "turns": 4,
            }
            vs._save_state_locked()
            vs._sessions.clear()
        vs._load_state()

        with mock.patch.object(vs, "_hub_post", return_value=(200, {
            "viewer_id": "viewer-stable",
            "can_write": True,
            "writer_token": "unlock-token",
        })) as post:
            state = vs._ensure_ready("zzc-public17-2642")

        self.assertEqual(state["viewer_id"], "viewer-stable")
        self.assertEqual(state["code"], "8231")
        self.assertEqual(state["token"], "unlock-token")
        self.assertTrue(state["can_write"])
        post.assert_called_once_with(vs.HUB_INTERNAL, "/internal/view/authorize", {
            "session": "zzc-public17-2642", "viewer_id": "viewer-stable",
        })
        self.assertEqual(os.stat(vs.STATE_FILE).st_mode & 0o777, 0o600)


class ProductionRendererTest(unittest.TestCase):
    def test_input_safety_bootstrap_uses_router_header(self):
        for enabled in (False,True):
            handler=object.__new__(vs._Handler)
            handler.headers={"X-DW-Session":"safe.zzc"}
            if enabled:handler.headers["X-DW-Inject-Safety-Verified"]="1"
            handler.wfile=io.BytesIO()
            handler.send_response=mock.Mock();handler.send_header=mock.Mock();handler.end_headers=mock.Mock()
            handler._serve_file()
            raw=handler.wfile.getvalue().decode()
            self.assertIn("const inputSafety = { enabled:"+str(enabled).lower()+",",raw,"IS_BOOTSTRAP_RENDER")

    def test_all_sessions_use_single_production_renderer(self):
        with tempfile.TemporaryDirectory() as tmp:
            renderer = os.path.join(tmp, "production-renderer.html")
            with open(renderer, "wb") as fh:
                fh.write(b"production renderer")
            with mock.patch.object(vs, "RENDERER_PATH", renderer):
                self.assertEqual(vs._read_renderer(), b"production renderer")

    def test_all_html_artifacts_are_free_of_production_backdoors(self):
        root = os.path.dirname(vs.__file__)
        forbidden = ("useMockApi", "?mock=1", "params.get('unlocked')", "mockEvents",
                     "mock-model", "demo-1a2b", "unlockCode: '1460'")
        html_files = [name for name in os.listdir(root) if name.endswith(".html")]
        self.assertEqual(html_files, ["renderer-canary-sse.html"])
        for name in html_files:
            with open(os.path.join(root, name), encoding="utf-8") as fh:
                text = fh.read()
            for token in forbidden:
                self.assertNotIn(token, text, f"{token!r} remains in {name}")

    def test_session_query_cannot_select_target_and_missing_session_fails_closed(self):
        handler = object.__new__(vs._Handler)
        handler.path = "/status?session=attacker-manager-0000"
        handler.headers = {}
        with mock.patch.object(vs, "DEFAULT_SESSION", ""):
            self.assertEqual(handler._session(), "")
        with mock.patch.object(vs, "DEFAULT_SESSION", "fixed-manager-2642"):
            self.assertEqual(handler._session(), "fixed-manager-2642")
        handler.headers = {"X-DW-Session": "trusted-manager-2642"}
        self.assertEqual(handler._session(), "trusted-manager-2642")

    def test_status_rejects_request_without_trusted_or_fixed_session(self):
        handler = object.__new__(vs._Handler)
        handler.path = "/status?session=attacker-manager-0000"
        handler.headers = {}
        handler.send_error = mock.Mock()
        with mock.patch.object(vs, "DEFAULT_SESSION", ""):
            handler._serve_status()
        handler.send_error.assert_called_once_with(400, "session required")

    def test_events_disables_reverse_proxy_buffering(self):
        handler = object.__new__(vs._Handler)
        handler.path = "/events"
        handler.headers = {"X-DW-Session": "zzc-public70-2642"}
        handler.wfile = io.BytesIO()
        handler.send_response = mock.Mock()
        handler.send_header = mock.Mock()
        handler.end_headers = mock.Mock()
        response = mock.Mock()
        response.status = 200
        response.readline.return_value = b""
        conn = mock.Mock()
        conn.getresponse.return_value = response
        with mock.patch.object(vs, "_ensure_ready"), mock.patch.object(vs.http.client, "HTTPConnection", return_value=conn):
            handler._serve_events()
        handler.send_header.assert_any_call("X-Accel-Buffering", "no")

    # ── R-V2-0105 件一：after／Last-Event-ID 校验后转给 Hub；id:／event: 行原样透传 ──
    def _events_call(self, path, headers=None, lines=(b"",)):
        handler = object.__new__(vs._Handler)
        handler.path = path
        handler.headers = dict({"X-DW-Session": "zzc-public70-2642"}, **(headers or {}))
        handler.wfile = io.BytesIO()
        handler.send_response = mock.Mock()
        handler.send_header = mock.Mock()
        handler.end_headers = mock.Mock()
        response = mock.Mock()
        response.status = 200
        response.readline.side_effect = list(lines) + [b""]
        conn = mock.Mock()
        conn.getresponse.return_value = response
        with mock.patch.object(vs, "_ensure_ready"), mock.patch.object(vs.http.client, "HTTPConnection", return_value=conn):
            handler._serve_events()
        return conn.request.call_args, handler.wfile.getvalue()

    def test_events_upstream_404_becomes_reasoned_sse_not_empty_success(self):
        handler = object.__new__(vs._Handler)
        handler.path = "/events"
        handler.headers = {"X-DW-Session": "zzc-public70-2642"}
        handler.wfile = io.BytesIO()
        handler.send_response = mock.Mock()
        handler.send_header = mock.Mock()
        handler.end_headers = mock.Mock()
        response = mock.Mock()
        response.status = 404
        response.read.return_value = b"view_identity_unresolved\n"
        conn = mock.Mock()
        conn.getresponse.return_value = response
        with mock.patch.object(vs, "_ensure_ready"), mock.patch.object(vs.http.client, "HTTPConnection", return_value=conn), mock.patch.object(vs.sys, "stderr", new=io.StringIO()) as stderr:
            handler._serve_events()
        handler.send_response.assert_called_once_with(200)
        self.assertEqual(handler.wfile.getvalue(), b'event: stream_unavailable\ndata: {"reason":"view_identity_unresolved"}\n\n')
        self.assertIn("status=404 reason=view_identity_unresolved", stderr.getvalue())

    def test_events_forwards_valid_after_to_hub(self):
        call, _ = self._events_call("/events?after=ab12cd-7")
        self.assertEqual(call.args, ("GET", "/internal/view/zzc-public70-2642/events?after=ab12cd-7"))
        self.assertEqual(call.kwargs.get("headers"), {})

    def test_events_drops_malformed_after(self):
        for bad in ("ab12-7%0AX-Evil:%201", "..%2Fx", "ZZ-1", "ab12-", "ab12-7-8", "a" * 40 + "-1"):
            with self.subTest(after=bad):
                call, _ = self._events_call("/events?after=" + bad)
                self.assertEqual(call.args, ("GET", "/internal/view/zzc-public70-2642/events"))

    def test_events_passes_valid_last_event_id_only(self):
        call, _ = self._events_call("/events", {"Last-Event-ID": "ab12cd-9"})
        self.assertEqual(call.kwargs.get("headers"), {"Last-Event-ID": "ab12cd-9"})
        call, _ = self._events_call("/events", {"Last-Event-ID": "ab12cd-9\r\nX: y"})
        self.assertEqual(call.kwargs.get("headers"), {})

    def test_events_named_heartbeat_skips_active_cost_projection(self):
        lines = (b": ping\n", b"event: heartbeat\n", b"data: {}\n", b"\n")
        subject = {"agent_id": "synthetic", "full_name": "zzc-public70-2642"}
        with mock.patch.object(vs, "COST_ACCOUNTING_MODE", "active"), \
             mock.patch.object(vs._Handler, "_mux_subject", return_value=subject), \
             mock.patch.object(vs, "_cost_projection") as projection, \
             mock.patch.object(vs._Handler, "_track_cost") as legacy:
            _, written = self._events_call("/events", lines=lines)
        self.assertEqual(written, b"".join(lines), "heartbeat must pass View before unsequenced cost guard")
        projection.assert_not_called()
        legacy.assert_not_called()

    def test_events_replay_gap_skips_unsequenced_cost_projection(self):
        lines = (b"event: replay_gap\n", b'data: {"reason":"overflow","epoch":"ab12"}\n', b"\n")
        subject = {"agent_id": "synthetic", "full_name": "zzc-public70-2642"}
        with mock.patch.object(vs, "COST_ACCOUNTING_MODE", "active"), \
             mock.patch.object(vs._Handler, "_mux_subject", return_value=subject), \
             mock.patch.object(vs, "_cost_projection") as projection:
            projection.return_value.apply.side_effect = ValueError("unsequenced projection")
            _, written = self._events_call("/events", lines=lines)
        self.assertEqual(written, b"".join(lines), "replay_gap must reach browser before projection rejects missing business id")
        projection.assert_not_called()

    def test_events_last_event_field_controls_cost_classification(self):
        lines = (b"event: heartbeat\n", b"event: message\n", b"id: ab12-2\n",
                 b'data: {"kind":"state_change","data":{"change":"turn_completed"}}\n', b"\n")
        subject = {"agent_id": "synthetic", "full_name": "zzc-public70-2642"}
        with mock.patch.object(vs, "COST_ACCOUNTING_MODE", "active"), \
             mock.patch.object(vs._Handler, "_mux_subject", return_value=subject), \
             mock.patch.object(vs, "_cost_projection") as projection:
            _, written = self._events_call("/events", lines=lines)
        self.assertEqual(written, b"".join(lines))
        projection.return_value.apply.assert_called_once()
        self.assertEqual(projection.return_value.apply.call_args.args[2], "ab12-2")

    def test_events_relays_id_and_event_lines_verbatim(self):
        lines = (b"id: ab12-1\n", b'data: {"kind":"assistant_text","text":"a"}\n', b"\n",
                 b"event: replay_gap\n", b'data: {"reason":"overflow","epoch":"ab12"}\n', b"\n")
        _, written = self._events_call("/events", lines=lines)
        self.assertEqual(written, b"".join(lines))

    def _render_for_public_base(self, public_base, public_origin=""):
        handler = object.__new__(vs._Handler)
        handler.headers = {"X-DW-Session": "zzc-public70-2642", "X-DW-Public-Origin": public_origin}
        handler.wfile = io.BytesIO()
        handler.send_response = mock.Mock()
        handler.send_header = mock.Mock()
        handler.end_headers = mock.Mock()
        renderer = b"const canonicalPublicOrigin=/* VS_PUBLIC_ORIGIN */ ''; const API={events:'/events',input:'/input',interrupt:'/interrupt',status:'/status',page:'/page'}"
        with mock.patch.object(vs, "PUBLIC_VIEW_BASE", public_base), \
                mock.patch.object(vs, "_read_renderer", return_value=renderer):
            handler._serve_file()
        return handler.wfile.getvalue().decode()

    def test_public_view_base_rewrites_canary_api_paths_once(self):
        rendered = self._render_for_public_base("/v2c/view")
        for endpoint in ("events", "input", "interrupt", "status", "page"):
            self.assertIn(f"'/v2c/view/zzc-public70-2642/{endpoint}'", rendered)
        self.assertNotIn("'/view/zzc-public70-2642/", rendered)

    def test_default_public_view_base_preserves_main_view_paths(self):
        rendered = self._render_for_public_base("/view")
        for endpoint in ("events", "input", "interrupt", "status", "page"):
            self.assertIn(f"'/view/zzc-public70-2642/{endpoint}'", rendered)

    def test_renderer_receives_canonical_public_origin_as_json(self):
        rendered = self._render_for_public_base("/view", "https://dw123.ai")
        self.assertIn('canonicalPublicOrigin="https://dw123.ai"', rendered)

    def test_renderer_origin_injection_escapes_script_delimiters(self):
        rendered = self._render_for_public_base("/view", "https://dw123.ai</script>")
        self.assertIn('canonicalPublicOrigin="https://dw123.ai\\u003c/script>"', rendered)

    def test_public_view_base_validation_fails_closed(self):
        self.assertEqual(vs._validate_public_view_base(" /v2c/view "), "/v2c/view")
        for value in ("", "/", "v2c/view", "/v2c/view/", "/v2c//view", "/v2c/../view",
                      "/v2c/./view", "/v2c/view?session=x", "/v2c/view#fragment", "https://host/v2c/view"):
            with self.subTest(value=value):
                with self.assertRaises(ValueError):
                    vs._validate_public_view_base(value)


class ViewerStabilityTest(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.old_file = vs.STATE_FILE
        vs.STATE_FILE = os.path.join(self.tmp.name, "state.json")
        with vs._state_lock:
            vs._sessions.clear()
        with vs._ready_locks_lock:
            vs._ready_locks.clear()

    def tearDown(self):
        vs.STATE_FILE = self.old_file
        self.tmp.cleanup()

    def test_parallel_first_requests_register_only_one_viewer(self):
        calls = []

        def fake_post(_base, path, obj):
            calls.append((path, dict(obj)))
            if not obj.get("viewer_id"):
                return 200, {"viewer_id": "viewer-stable", "code": "6613"}
            return 200, {"viewer_id": "viewer-stable", "can_write": False}

        results = []
        with mock.patch.object(vs, "_hub_post", side_effect=fake_post):
            threads = [threading.Thread(target=lambda: results.append(vs._ensure_ready("reviewer"))) for _ in range(2)]
            for thread in threads:
                thread.start()
            for thread in threads:
                thread.join()

        registrations = [obj for path, obj in calls if path == "/internal/view/authorize" and not obj.get("viewer_id")]
        self.assertEqual(len(registrations), 1)
        self.assertEqual([result["viewer_id"] for result in results], ["viewer-stable", "viewer-stable"])
        self.assertEqual([result["code"] for result in results], ["6613", "6613"])

    def test_transient_authorize_failure_keeps_cached_viewer_and_unlock(self):
        state = vs._sess_state("reviewer")
        state.update({"viewer_id": "viewer-stable", "code": "6613", "token": "token", "can_write": True})

        with mock.patch.object(vs, "_hub_post", return_value=(0, {"error": "timeout"})):
            result = vs._ensure_ready("reviewer")

        self.assertEqual(result["viewer_id"], "viewer-stable")
        self.assertEqual(result["code"], "6613")
        self.assertEqual(result["token"], "token")
        self.assertTrue(result["can_write"])


class ControlForwardTest(unittest.TestCase):
    """走甲最小 control(pre-injection cancel):过 page 写权 → 转发 hub、G-ADDR 线格式。"""

    def setUp(self):
        with vs._state_lock:
            vs._sessions.clear()

    def test_cancel_with_write_permission_forwards_g_addr(self):
        sess = "zzc-public17-2642"
        with mock.patch.object(vs, "_ensure_ready", return_value={"viewer_id": "v1", "token": "wtok"}), \
             mock.patch.object(vs, "_hub_post", return_value=(200, {"ok": True})) as post:
            ok, code = vs._forward_control(sess, "cancel", "msg_abc", "d-001")
        self.assertTrue(ok)
        self.assertEqual(code, 200)
        # 锁定线格式(VS→hub, dev55 2026-07-21):POST /internal/view/{session}/cancel,
        # 写权(viewer_id+token) + G-ADDR(message_id+delivery_id,注入前无 turn_id);
        # path 即表 cancel,不带 kind。
        post.assert_called_once_with(vs.HUB_INTERNAL, f"/internal/view/{sess}/cancel", {
            "viewer_id": "v1", "token": "wtok",
            "message_id": "msg_abc", "delivery_id": "d-001",
        })

    def test_no_write_permission_does_not_forward(self):
        # 无 writer token = 未解锁/无写权 → 不转发(别裸),403。
        with mock.patch.object(vs, "_ensure_ready", return_value={"viewer_id": "v1", "token": ""}), \
             mock.patch.object(vs, "_hub_post") as post:
            ok, code = vs._forward_control("s", "cancel", "msg_abc", "d-001")
        self.assertFalse(ok)
        self.assertEqual(code, 403)
        post.assert_not_called()

    def test_unknown_kind_rejected(self):
        # 走甲最小 scope:仅 cancel;其余 control kind 拒(400),不碰 hub。
        with mock.patch.object(vs, "_hub_post") as post:
            ok, code = vs._forward_control("s", "resume", "msg_abc", "d-001")
        self.assertFalse(ok)
        self.assertEqual(code, 400)
        post.assert_not_called()

    def test_missing_g_addr_rejected(self):
        with mock.patch.object(vs, "_hub_post") as post:
            ok, code = vs._forward_control("s", "cancel", "", "d-001")  # 缺 message_id
        self.assertFalse(ok)
        self.assertEqual(code, 400)
        post.assert_not_called()


class ControlForwardV2Test(unittest.TestCase):
    """V2 真删除链 control:page 授权(authorize_page)+ 签名转发 hub V2 cancel。
    四态返回码(07-19 教训不压 403)+ 幂等 duplicate + 接通路不修竞态边界。"""

    def _store(self, authorized=True):
        store = mock.MagicMock()
        store.authorize_page.return_value = authorized
        return store

    def test_v2_authorized_success_forwards_and_records(self):
        store = self._store(authorized=True)
        rid = "a" * 32
        with mock.patch.object(vs, "_get_page_store", return_value=store), \
             mock.patch.object(vs, "_hub_v2_cancel", return_value=(200, {"ok": True})) as hc:
            status, ok = vs._forward_control_v2("sess", "pg", "ptok", rid, "msg", "d-001")
        self.assertEqual((status, ok), (200, True))
        # 签名转发线格式:hub V2 cancel = (session, page_id, request_id, message_id, delivery_id)
        hc.assert_called_once_with("sess", "pg", rid, "msg", "d-001")
        store.authorize_page.assert_called_once_with("pg", "ptok", "sess")
        store.record_successful_write.assert_called_once_with("pg", "ptok")

    def test_v2_duplicate_is_idempotent_ok_true(self):
        # 幂等:重试同 request_id → hub 返 duplicate:true → 仍 ok:true(不报错、不再撤)。
        store = self._store(authorized=True)
        with mock.patch.object(vs, "_get_page_store", return_value=store), \
             mock.patch.object(vs, "_hub_v2_cancel",
                               return_value=(200, {"ok": True, "duplicate": True})):
            status, ok = vs._forward_control_v2("sess", "pg", "ptok", "rid", "msg", "d-001")
        self.assertEqual((status, ok), (200, True))

    def test_v2_missing_page_credentials_is_400_no_hub(self):
        store = self._store(authorized=True)
        with mock.patch.object(vs, "_get_page_store", return_value=store), \
             mock.patch.object(vs, "_hub_v2_cancel") as hc:
            status, ok = vs._forward_control_v2("sess", "", "ptok", "rid", "msg", "d-001")
        self.assertEqual((status, ok), (400, False))  # 缺 page 凭证 = 请求错,非未鉴权
        hc.assert_not_called()
        store.authorize_page.assert_not_called()

    def test_v2_authorize_page_fail_is_403_distinct_no_hub(self):
        # 真·未鉴权 → 403(与 404 路由缺失、5xx 不可达 严格区分),不转发。
        store = self._store(authorized=False)
        with mock.patch.object(vs, "_get_page_store", return_value=store), \
             mock.patch.object(vs, "_hub_v2_cancel") as hc:
            status, ok = vs._forward_control_v2("sess", "pg", "ptok", "rid", "msg", "d-001")
        self.assertEqual((status, ok), (403, False))
        hc.assert_not_called()

    def test_v2_hub_not_cancelable_409_is_ok_false_not_error(self):
        # hub 409 = 注入前条目已终态/已注入 → 取消未生效(200 ok:false),非未发出。
        store = self._store(authorized=True)
        with mock.patch.object(vs, "_get_page_store", return_value=store), \
             mock.patch.object(vs, "_hub_v2_cancel", return_value=(409, {"error": "not cancelable"})):
            status, ok = vs._forward_control_v2("sess", "pg", "ptok", "rid", "msg", "d-001")
        self.assertEqual((status, ok), (200, False))
        store.record_successful_write.assert_not_called()

    def test_v2_hub_unreachable_is_502_not_403(self):
        # hub 5xx/网络错 → 502(未发出),绝不压成 403(07-19 一个码掩三根因的教训)。
        store = self._store(authorized=True)
        for hub_code in (0, 500, 502, 503):
            with mock.patch.object(vs, "_get_page_store", return_value=store), \
                 mock.patch.object(vs, "_hub_v2_cancel", return_value=(hub_code, {"error": "x"})):
                status, ok = vs._forward_control_v2("sess", "pg", "ptok", "rid", "msg", "d-001")
            self.assertEqual((status, ok), (502, False), f"hub {hub_code} 应 502 未发出、不压 403")


class RetryForwardV2Test(unittest.TestCase):
    def test_retry_requires_page_authority_and_forwards_delivery_id(self):
        store = mock.MagicMock()
        store.authorize_page.return_value = True
        with mock.patch.object(vs, "_get_page_store", return_value=store), \
             mock.patch.object(vs, "_hub_v2_retry", return_value=(200, {"ok": True})) as hub:
            status, ok = vs._forward_control_v2_retry("sess", "page", "token", "a" * 32, "delivery")
        self.assertEqual((status, ok), (200, True))
        hub.assert_called_once_with("sess", "page", "a" * 32, "delivery")
        store.authorize_page.assert_called_once_with("page", "token", "sess")
        store.record_successful_write.assert_called_once_with("page", "token")

    def test_retry_denies_invalid_page_authority(self):
        store = mock.MagicMock()
        store.authorize_page.return_value = False
        with mock.patch.object(vs, "_get_page_store", return_value=store), \
             mock.patch.object(vs, "_hub_v2_retry") as hub:
            status, ok = vs._forward_control_v2_retry("sess", "page", "token", "a" * 32, "delivery")
        self.assertEqual((status, ok), (403, False))
        hub.assert_not_called()


class InterruptForwardTest(unittest.TestCase):
    """legacy interrupt:过 page 写权 → 转发 hub legacy interrupt、G-ADDR=delivery_id+turn_id。"""

    def setUp(self):
        with vs._state_lock:
            vs._sessions.clear()

    def test_interrupt_with_write_permission_forwards_g_addr(self):
        sess = "zzc-public17-2642"
        with mock.patch.object(vs, "_ensure_ready", return_value={"viewer_id": "v1", "token": "wtok"}), \
             mock.patch.object(vs, "_hub_post", return_value=(200, {"ok": True})) as post:
            ok, code = vs._forward_interrupt(sess, "d-001", "t-9")
        self.assertTrue(ok)
        self.assertEqual(code, 200)
        # 线格式:POST /internal/view/{session}/interrupt,写权(viewer_id+token) +
        # G-ADDR(delivery_id+turn_id,注入后打运行中 turn,故带 turn_id、无 message_id)。
        post.assert_called_once_with(vs.HUB_INTERNAL, f"/internal/view/{sess}/interrupt", {
            "viewer_id": "v1", "token": "wtok",
            "delivery_id": "d-001", "turn_id": "t-9",
        })

    def test_no_write_permission_does_not_forward(self):
        with mock.patch.object(vs, "_ensure_ready", return_value={"viewer_id": "v1", "token": ""}), \
             mock.patch.object(vs, "_hub_post") as post:
            ok, code = vs._forward_interrupt("s", "d-001", "t-9")
        self.assertFalse(ok)
        self.assertEqual(code, 403)
        post.assert_not_called()

    def test_missing_g_addr_rejected(self):
        with mock.patch.object(vs, "_hub_post") as post:
            ok, code = vs._forward_interrupt("s", "d-001", "")  # 缺 turn_id
        self.assertFalse(ok)
        self.assertEqual(code, 400)
        post.assert_not_called()


class InterruptForwardV2Test(unittest.TestCase):
    """V2 中断链:page 授权(authorize_page)+ 签名转发 hub V2 interrupt。
    四态返回码(不压 403)+ 幂等 duplicate;与 _forward_control_v2 同构、地址键换 delivery_id+turn_id。"""

    def _store(self, authorized=True):
        store = mock.MagicMock()
        store.authorize_page.return_value = authorized
        return store

    def test_v2_authorized_success_forwards_and_records(self):
        store = self._store(authorized=True)
        rid = "a" * 32
        with mock.patch.object(vs, "_get_page_store", return_value=store), \
             mock.patch.object(vs, "_hub_v2_interrupt", return_value=(200, {"ok": True})) as hi:
            status, ok = vs._forward_interrupt_v2("sess", "pg", "ptok", rid, "d-001", "t-9")
        self.assertEqual((status, ok), (200, True))
        # 签名转发线格式:hub V2 interrupt = (session, page_id, request_id, delivery_id, turn_id)。
        hi.assert_called_once_with("sess", "pg", rid, "d-001", "t-9")
        store.authorize_page.assert_called_once_with("pg", "ptok", "sess")
        store.record_successful_write.assert_called_once_with("pg", "ptok")

    def test_v2_duplicate_is_idempotent_ok_true(self):
        store = self._store(authorized=True)
        with mock.patch.object(vs, "_get_page_store", return_value=store), \
             mock.patch.object(vs, "_hub_v2_interrupt",
                               return_value=(200, {"ok": True, "duplicate": True})):
            status, ok = vs._forward_interrupt_v2("sess", "pg", "ptok", "rid", "d-001", "t-9")
        self.assertEqual((status, ok), (200, True))

    def test_v2_missing_page_credentials_is_400_no_hub(self):
        store = self._store(authorized=True)
        with mock.patch.object(vs, "_get_page_store", return_value=store), \
             mock.patch.object(vs, "_hub_v2_interrupt") as hi:
            status, ok = vs._forward_interrupt_v2("sess", "", "ptok", "rid", "d-001", "t-9")
        self.assertEqual((status, ok), (400, False))  # 缺 page 凭证 = 请求错,非未鉴权
        hi.assert_not_called()
        store.authorize_page.assert_not_called()

    def test_v2_authorize_page_fail_is_403_distinct_no_hub(self):
        store = self._store(authorized=False)
        with mock.patch.object(vs, "_get_page_store", return_value=store), \
             mock.patch.object(vs, "_hub_v2_interrupt") as hi:
            status, ok = vs._forward_interrupt_v2("sess", "pg", "ptok", "rid", "d-001", "t-9")
        self.assertEqual((status, ok), (403, False))
        hi.assert_not_called()

    def test_v2_hub_offline_409_is_ok_false_not_error(self):
        # hub 409 = 会话离线/无活连接、当前不可中断 → 200 ok:false,非未发出(非错误)。
        store = self._store(authorized=True)
        with mock.patch.object(vs, "_get_page_store", return_value=store), \
             mock.patch.object(vs, "_hub_v2_interrupt", return_value=(409, {"ok": False})):
            status, ok = vs._forward_interrupt_v2("sess", "pg", "ptok", "rid", "d-001", "t-9")
        self.assertEqual((status, ok), (200, False))
        store.record_successful_write.assert_not_called()

    def test_v2_hub_unreachable_or_sigfail_is_502_not_403(self):
        # hub 5xx/网络/401 验签失败 → 502(未发出),绝不压成 403(07-19 教训)。401 也走 502。
        store = self._store(authorized=True)
        for hub_code in (0, 401, 500, 502, 503):
            with mock.patch.object(vs, "_get_page_store", return_value=store), \
                 mock.patch.object(vs, "_hub_v2_interrupt", return_value=(hub_code, {"error": "x"})):
                status, ok = vs._forward_interrupt_v2("sess", "pg", "ptok", "rid", "d-001", "t-9")
            self.assertEqual((status, ok), (502, False), f"hub {hub_code} 应 502 未发出、不压 403")


class TasksSnapshotTest(unittest.TestCase):
    """GET /tasks 全局看板快照:fail-closed 恒返 {tasks:list}、绝不抛/404/5xx(免背景轮询噪声)。"""

    def test_no_file_returns_empty_board(self):
        with mock.patch.object(vs, "VS_TASKS_FILE", ""):
            self.assertEqual(vs._read_tasks_snapshot(), {"project": "", "tasks": []})

    def test_valid_file_returned_verbatim(self):
        import tempfile, os, json as _json
        payload = {"project": "DingWei", "tasks": [{"id": "t1", "status": "in_progress"}]}
        fd, p = tempfile.mkstemp(suffix=".json")
        try:
            with os.fdopen(fd, "w") as fh:
                _json.dump(payload, fh)
            with mock.patch.object(vs, "VS_TASKS_FILE", p):
                self.assertEqual(vs._read_tasks_snapshot(), payload)
        finally:
            os.unlink(p)

    def test_missing_file_fails_closed(self):
        with mock.patch.object(vs, "VS_TASKS_FILE", "/nonexistent/tasks-xyz.json"):
            self.assertEqual(vs._read_tasks_snapshot(), {"project": "", "tasks": []})

    def test_bad_json_fails_closed(self):
        import tempfile, os
        fd, p = tempfile.mkstemp(suffix=".json")
        try:
            with os.fdopen(fd, "w") as fh:
                fh.write("{not valid json")
            with mock.patch.object(vs, "VS_TASKS_FILE", p):
                self.assertEqual(vs._read_tasks_snapshot(), {"project": "", "tasks": []})
        finally:
            os.unlink(p)

    def test_wrong_shape_fails_closed(self):
        import tempfile, os, json as _json
        fd, p = tempfile.mkstemp(suffix=".json")
        try:
            with os.fdopen(fd, "w") as fh:
                _json.dump({"tasks": "not-a-list"}, fh)  # tasks 不是 list
            with mock.patch.object(vs, "VS_TASKS_FILE", p):
                self.assertEqual(vs._read_tasks_snapshot(), {"project": "", "tasks": []})
        finally:
            os.unlink(p)


if __name__ == "__main__":
    unittest.main()


class InjectionSafetyAuthorizationTest(unittest.TestCase):
    def call(self, authorized, safety=True, mixed=False):
        payload={"page_id":"page","page_token":"synthetic-page-token","request_id":"a"*32,"text":"" if safety else "human submission"}
        if safety:payload["input_safety"]={"action":"register"}
        if mixed:payload["text"]="must not become a business message"
        raw=json.dumps(payload).encode()
        handler=object.__new__(vs._Handler);handler.path="/input"
        handler.headers={"X-DW-Session":"safe.zzc","Content-Length":str(len(raw))}
        handler.rfile=io.BytesIO(raw);handler._json_response=mock.Mock()
        store=mock.MagicMock();store.authorize_page.return_value=authorized
        with mock.patch.object(vs,"VIEW_UNLOCK_V2",True),mock.patch.object(vs,"_get_page_store",return_value=store),mock.patch.object(vs,"_hub_v2_input",return_value=(200,{"ok":True,"input_safety":{"state":"registered"}})) as forward:
            handler.do_POST()
        return handler,store,forward

    def test_control_keeps_existing_page_expiry_and_authorization(self):
        handler,store,forward=self.call(True)
        self.assertEqual(handler._json_response.call_args.args[0],200)
        self.assertEqual(forward.call_args.kwargs["input_safety"],{"action":"register"})
        store.record_successful_write.assert_not_called() # IS_CONTROL_NOT_USER_ACTIVITY
        handler,store,forward=self.call(False)
        self.assertEqual(handler._json_response.call_args.args[0],403)
        forward.assert_not_called()
        handler,store,forward=self.call(True,mixed=True)
        self.assertEqual(handler._json_response.call_args.args[0],400)
        forward.assert_not_called()

    def test_human_submission_still_records_user_activity(self):
        handler,store,forward=self.call(True,safety=False)
        self.assertEqual(handler._json_response.call_args.args[0],200)
        store.record_successful_write.assert_called_once_with("page","synthetic-page-token")
