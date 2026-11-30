#!/usr/bin/env python3

import tempfile
import http.client
import socket
import threading
import subprocess
import unittest
from pathlib import Path
from unittest import mock

import vm_agent


class WorkspaceInventoryTest(unittest.TestCase):
    def test_all_accessible_virtualbox_vms_join_workspace_without_exclusions(self):
        with (
            mock.patch.object(vm_agent, "ALLOWED_VMS", ("openEuler", "missingVM")),
            mock.patch.object(vm_agent, "run_vbox", return_value=(
                '"DragonLab-Node-02" {id2}\n'
                '"<inaccessible>" {id-bad}\n'
                '"Ubuntu-Test" {id3}\n'
                '"openEuler" {id1}\n'
            )),
        ):
            self.assertEqual(
                vm_agent.managed_vm_names(),
                ("openEuler", "DragonLab-Node-02", "Ubuntu-Test"),
            )

    def test_only_vm_processes_older_than_the_running_vboxsvc_are_orphans(self):
        def stat(pid, name, parent, started):
            return f"{pid} ({name}) S {parent} " + " ".join(["0"] * 17) + f" {started} 0\n"

        with tempfile.TemporaryDirectory() as tmp:
            proc = Path(tmp)
            for pid, name, parent, started in (
                (500, "VBoxSVC", 1, 9000),         # current management service
                (101, "VBoxHeadless", 1, 1000),    # left by the crashed service
                (600, "VBoxHeadless", 500, 9100),  # restarted VM, child of the service
                (700, "VBoxHeadless", 1, 9500),    # started outside the service later
                (102, "bash", 1, 1000),
            ):
                (proc / str(pid)).mkdir()
                (proc / str(pid) / "comm").write_text(name + "\n")
                (proc / str(pid) / "stat").write_text(stat(pid, name, parent, started))
            pid_file = proc / "manager.pid"
            pid_file.write_text("500\n")
            with mock.patch.object(vm_agent, "VBOXSVC_PID_PATH", pid_file):
                self.assertEqual(vm_agent.orphaned_vm_processes(proc), [101])
            pid_file.write_text("102\n")  # stale PID file: never guess
            with mock.patch.object(vm_agent, "VBOXSVC_PID_PATH", pid_file):
                self.assertEqual(vm_agent.orphaned_vm_processes(proc), [])

    def test_unbound_nat_forwards_of_a_running_vm_are_reported(self):
        with tempfile.TemporaryDirectory() as tmp:
            table = Path(tmp) / "tcp"
            table.write_text(
                "  sl  local_address rem_address   st\n"
                "   0: 0100007F:07D0 00000000:0000 0A\n"   # 127.0.0.1:2000 LISTEN
                "   1: 0100007F:07D1 0100007F:9C40 01\n"   # 127.0.0.1:2001 ESTABLISHED
                "   2: 00000000:3445 00000000:0000 0A\n"   # 0.0.0.0:13381 LISTEN
            )
            listening = vm_agent.listening_tcp_addresses((table,))
        self.assertEqual(listening, {("127.0.0.1", 2000), ("0.0.0.0", 13381)})
        values = {
            "nic1": "nat",
            "Forwarding(0)": "ensp-lsw1,tcp,127.0.0.1,2000,,2000",
            "Forwarding(1)": "ensp-lsw2,tcp,127.0.0.1,2001,,2001",
            "Forwarding(2)": "rdp,tcp,172.19.0.1,13381,,3389",
            "Forwarding(3)": "dns,udp,127.0.0.1,5353,,53",
        }
        self.assertEqual(
            vm_agent.missing_port_forwards(values, listening),
            ["ensp-lsw2,tcp,127.0.0.1,2001,,2001"],
        )
        self.assertEqual(vm_agent.missing_port_forwards({**values, "nic1": "bridged"}, listening), [])

    def test_switch_console_port_from_inventory_wins_over_name_number(self):
        with tempfile.TemporaryDirectory() as tmp:
            path = Path(tmp) / "workspace-consoles.json"
            path.write_text(
                '{"switches": [{"name": "S5700-EOR", "id": 17, "console_port": 2002},'
                ' {"name": "S5700-SW2-MGMT", "id": 16, "console_port": 2003},'
                ' {"name": "S5700-LSW2", "id": 8},'
                ' {"name": "S5700-OTHER", "id": 9, "console_port": 8080}]}'
            )
            with mock.patch.object(vm_agent, "WORKSPACE_CONSOLES_PATH", path):
                self.assertEqual(
                    vm_agent.ensp_switch_targets(),
                    [("S5700-EOR", 2002), ("S5700-SW2-MGMT", 2003), ("S5700-LSW2", 2001)],
                )

    def test_workspace_statuses_report_endpoints_and_invalidate_switches_when_win7_stops(self):
        with (
            tempfile.TemporaryDirectory() as directory,
            mock.patch.object(vm_agent, "reconcile_vm_lifecycle"),
            mock.patch.object(vm_agent.UnixHTTPServer, "reconcile_idle_saves"),
            mock.patch.object(vm_agent, "heal_vm_host_state"),
            mock.patch.object(vm_agent, "WORKSPACE_CONSOLES_PATH", Path(directory) / "missing.json"),
            mock.patch.object(vm_agent, "load_idle_save_minutes", return_value=30),
            mock.patch.object(vm_agent, "probe_tcp_reachable", side_effect=[True, False, True, True]),
            mock.patch.object(vm_agent, "probe_ensp_switch_state", side_effect=["running", "stopped"]) as sw_probe,
        ):
            path = str(Path(directory) / "agent.sock")
            server = vm_agent.UnixHTTPServer(path, vm_agent.Handler)
            try:
                first = server.workspace_statuses([{"name": "win7", "state": "running"}])
                self.assertEqual(first["Kindle"], {"state": "running"})
                self.assertEqual(first["Debian"], {"state": "offline"})
                self.assertEqual(first["S5700-LSW1"], {"state": "running"})
                self.assertEqual(first["S5700-LSW2"], {"state": "stopped"})
                self.assertEqual(sw_probe.call_count, 2)

                # Cache hit while win7 remains running does not re-probe.
                cached = server.workspace_statuses([{"name": "win7", "state": "running"}])
                self.assertEqual(cached, first)
                self.assertEqual(sw_probe.call_count, 2)

                # Stopping win7 bypasses TTL cache so switches update immediately.
                with mock.patch.object(vm_agent, "probe_ensp_switch_state", return_value="stopped") as stop_probe:
                    after_stop = server.workspace_statuses([{"name": "win7", "state": "saved"}])
                self.assertEqual(after_stop["S5700-LSW1"], {"state": "stopped"})
                self.assertEqual(stop_probe.call_count, 2)
            finally:
                server.server_close()


class VirtualMachineLifecycleTest(unittest.TestCase):
    def setUp(self) -> None:
        self.temporary_directory = tempfile.TemporaryDirectory()
        self.addCleanup(self.temporary_directory.cleanup)
        self.marker = Path(self.temporary_directory.name) / "saved-for-win11"
        self.marker_patch = mock.patch.object(vm_agent, "LIFECYCLE_MARKER", self.marker)
        self.marker_patch.start()
        self.addCleanup(self.marker_patch.stop)

    def test_reconcile_saves_feiniu_while_win11_is_running(self) -> None:
        for active_state in ("running", "restoring"):
            with self.subTest(windows_state=active_state):
                self.marker.unlink(missing_ok=True)
                states = {"win11": active_state, "feiniu": "running"}
                commands: list[tuple[str, ...]] = []

                def run_vbox(*args: str, timeout: int = 20) -> str:
                    commands.append(args)
                    if args[:3] == ("controlvm", "feiniu", "savestate"):
                        states["feiniu"] = "saved"
                    return ""

                with (
                    mock.patch.object(
                        vm_agent,
                        "machine_info",
                        side_effect=lambda name: {"state": states[name]},
                    ),
                    mock.patch.object(vm_agent, "run_vbox", side_effect=run_vbox),
                ):
                    vm_agent.reconcile_vm_lifecycle()

                self.assertEqual(commands, [("controlvm", "feiniu", "savestate")])
                self.assertTrue(self.marker.exists())

    def test_reconcile_restores_only_feiniu_saved_by_agent(self) -> None:
        states = {
            "win11": {"state": "powered_off", "cpu_count": 4, "memory_mb": 4096},
            "feiniu": {"state": "saved"},
        }
        self.marker.write_text("saved\n", encoding="utf-8")

        def run_vbox(*args: str, timeout: int = 20) -> str:
            if args[:2] == ("startvm", "feiniu"):
                states["feiniu"]["state"] = "running"
            return ""

        with (
            mock.patch.object(
                vm_agent,
                "machine_info",
                side_effect=lambda name: states[name],
            ),
            mock.patch.object(vm_agent, "run_vbox", side_effect=run_vbox) as run,
            mock.patch.object(vm_agent.subprocess, "run"),
        ):
            vm_agent.reconcile_vm_lifecycle()

        run.assert_called_once_with("startvm", "feiniu", "--type", "headless", timeout=30)
        self.assertFalse(self.marker.exists())

    def test_fnos_bridge_is_prepared_before_start_but_windows_is_not_changed(self) -> None:
        events = []
        with (
            mock.patch.object(vm_agent.subprocess, "run", side_effect=lambda *args, **kwargs: events.append("prepare")),
            mock.patch.object(vm_agent, "run_vbox", side_effect=lambda *args, **kwargs: events.append(args[1])),
        ):
            vm_agent.start_machine("feiniu")
            vm_agent.start_machine("win11")
        self.assertEqual(events, ["prepare", "feiniu", "win11"])

    def test_failed_bridge_preparation_does_not_start_fnos(self) -> None:
        with (
            mock.patch.object(vm_agent.subprocess, "run", side_effect=subprocess.CalledProcessError(1, "prepare")),
            mock.patch.object(vm_agent, "run_vbox") as run,
        ):
            with self.assertRaises(subprocess.CalledProcessError):
                vm_agent.start_machine("feiniu")
        run.assert_not_called()

    def test_powered_off_win11_receives_requested_resources(self) -> None:
        with mock.patch.object(vm_agent, "run_vbox") as run:
            vm_agent.configure_windows_resources(
                {"state": "powered_off", "cpu_count": 2, "memory_mb": 3072}
            )

        run.assert_called_once_with(
            "modifyvm", "win11", "--cpus", "4", "--memory", "4096"
        )


class IdleSaveTest(unittest.TestCase):
    def test_rdp_forwarding_port_is_read_from_virtualbox_configuration(self) -> None:
        with mock.patch.object(
            vm_agent,
            "machine_readable_values",
            return_value={
                'Forwarding(0)': "rdp,tcp,172.19.0.1,13389,,3389",
                'Forwarding(1)': "ssh,tcp,127.0.0.1,2222,,22",
            },
        ):
            self.assertEqual(vm_agent.rdp_port_for_machine("win11"), 13389)

    def test_inactive_running_windows_machine_is_saved(self) -> None:
        server = mock.Mock()
        server.idle_save_minutes = 30
        server.last_control_activity = {"win11": 100.0}
        server.last_vm_states = {"win11": "running"}
        server.rdp_ports = {"win11": 13389}

        with (
            mock.patch.object(vm_agent, "IDLE_SAVE_VMS", ("win11",)),
            mock.patch.object(vm_agent.time, "monotonic", return_value=2000.0),
            mock.patch.object(
                vm_agent, "machine_info", return_value={"state": "running"}
            ),
            mock.patch.object(
                vm_agent, "has_established_connection", return_value=False
            ),
            mock.patch.object(vm_agent, "run_vbox") as run,
        ):
            vm_agent.UnixHTTPServer.reconcile_idle_saves(server)

        run.assert_called_once_with("controlvm", "win11", "savestate", timeout=110)
        self.assertEqual(server.last_vm_states["win11"], "saved")

    def test_save_left_paused_by_a_stalled_device_is_retried(self) -> None:
        stalled = subprocess.TimeoutExpired("VBoxManage", 110)
        with (
            mock.patch.object(vm_agent, "run_vbox", side_effect=[stalled, ""]) as run,
            mock.patch.object(vm_agent, "machine_info", return_value={"state": "paused"}),
        ):
            vm_agent.save_machine_state("win7")

        self.assertEqual(
            run.call_args_list,
            [
                mock.call("controlvm", "win7", "savestate", timeout=110),
                mock.call("controlvm", "win7", "savestate", timeout=60),
            ],
        )

    def test_failed_save_of_a_running_vm_is_not_retried(self) -> None:
        with (
            mock.patch.object(vm_agent, "run_vbox", side_effect=RuntimeError("busy")) as run,
            mock.patch.object(vm_agent, "machine_info", return_value={"state": "running"}),
        ):
            with self.assertRaises(RuntimeError):
                vm_agent.save_machine_state("win7")

        run.assert_called_once()

    def test_active_rdp_connection_refreshes_activity_without_saving(self) -> None:
        server = mock.Mock()
        server.idle_save_minutes = 1
        server.last_control_activity = {"win7": 100.0}
        server.last_vm_states = {"win7": "running"}
        server.rdp_ports = {"win7": 13390}

        with (
            mock.patch.object(vm_agent, "IDLE_SAVE_VMS", ("win7",)),
            mock.patch.object(vm_agent.time, "monotonic", return_value=500.0),
            mock.patch.object(
                vm_agent, "machine_info", return_value={"state": "running"}
            ),
            mock.patch.object(
                vm_agent, "has_established_connection", return_value=True
            ),
            mock.patch.object(vm_agent, "run_vbox") as run,
        ):
            vm_agent.UnixHTTPServer.reconcile_idle_saves(server)

        run.assert_not_called()
        self.assertEqual(server.last_control_activity["win7"], 500.0)

    def test_settings_update_persists_without_resetting_inactivity(self) -> None:
        server = mock.Mock()
        server.settings_lock = threading.Lock()
        server.last_control_activity = {"winXP": 1.0, "win7": 2.0}

        with mock.patch.object(
            vm_agent, "persist_idle_save_minutes"
        ) as persist:
            vm_agent.UnixHTTPServer.update_idle_save_minutes(server, 45)

        persist.assert_called_once_with(45)
        self.assertEqual(server.idle_save_minutes, 45)
        self.assertEqual(server.last_control_activity, {"winXP": 1.0, "win7": 2.0})


class AgentResponsivenessTest(unittest.TestCase):
    def test_interrupted_restore_remains_startable_without_discarding_saved_state(self) -> None:
        handler = mock.Mock()
        values = {"VMState": "aborted-saved", "memory": "1024", "cpus": "2", "ostype": "Windows XP (32-bit)"}
        with (
            mock.patch.object(vm_agent, "machine_readable_values", return_value=values),
            mock.patch.object(vm_agent, "run_vbox") as run,
        ):
            self.assertEqual(vm_agent.machine_info("winXP")["state"], "saved")
            vm_agent.Handler.handle_action(handler, "winXP", {"action": "start"})
        run.assert_called_once_with("startvm", "winXP", "--type", "headless", timeout=30)

    def test_listing_machines_does_not_run_lifecycle_mutations(self) -> None:
        handler = mock.Mock()
        handler.path = "/v1/vms"
        with (
            mock.patch.object(vm_agent, "reconcile_vm_lifecycle") as reconcile,
            mock.patch.object(vm_agent, "machine_info", side_effect=lambda name: {"name": name, "state": "saved"}),
        ):
            vm_agent.Handler.do_GET(handler)
        reconcile.assert_not_called()
        self.assertEqual(handler.send_json.call_args.args[0], 200)


    def test_mouse_input_uses_bounded_sdk_process_and_preserves_coordinates(self) -> None:
        handler = mock.Mock()
        with (
            mock.patch.object(vm_agent, "machine_info", return_value={"state": "running"}),
            mock.patch.object(vm_agent.subprocess, "run", return_value=subprocess.CompletedProcess([], 0, "", "")) as run,
        ):
            vm_agent.Handler.handle_mouse(handler, "win7", {"x": 0, "y": 65535, "buttons": 1})
        self.assertEqual(run.call_args.args[0][-4:], ["win7", "0", "65535", "1"])
        self.assertEqual(run.call_args.kwargs["timeout"], 10)
        handler.send_json.assert_called_once_with(200, {"success": True})
        handler.server.mark_control_activity.assert_called_once_with("win7")

    def test_settings_remain_available_while_lifecycle_query_is_blocked(self) -> None:
        entered = threading.Event()
        release = threading.Event()
        def blocked_lifecycle() -> None:
            entered.set()
            release.wait(5)

        with (
            tempfile.TemporaryDirectory() as directory,
            mock.patch.object(vm_agent, "reconcile_vm_lifecycle", side_effect=blocked_lifecycle),
            mock.patch.object(vm_agent.UnixHTTPServer, "reconcile_idle_saves"),
            mock.patch.object(vm_agent, "heal_vm_host_state"),
            mock.patch.object(vm_agent, "load_idle_save_minutes", return_value=30),
        ):
            path = str(Path(directory) / "agent.sock")
            server = vm_agent.UnixHTTPServer(path, vm_agent.Handler)
            worker = threading.Thread(target=server.serve_forever, daemon=True)
            worker.start()
            connection = http.client.HTTPConnection("localhost", timeout=1)
            connection.sock = socket.socket(socket.AF_UNIX)
            connection.sock.settimeout(1)
            try:
                self.assertTrue(entered.wait(2), "maintenance did not start")
                connection.sock.connect(path)
                connection.request("GET", "/v1/settings")
                response = connection.getresponse()
                self.assertEqual(response.status, 200)
                self.assertIn(b'"idle_save_minutes": 30', response.read())
            finally:
                connection.close()
                release.set()
                server.shutdown()
                worker.join(2)
                server.server_close()


if __name__ == "__main__":
    unittest.main()


class ManagedServiceRecoveryTest(unittest.TestCase):
    def test_missing_managed_pid_rejects_commands_without_auto_spawning_vboxsvc(self):
        with (mock.patch.dict(vm_agent.os.environ, {"VM_AGENT_REQUIRE_MANAGED_SERVICE": "1"}),
              mock.patch.object(Path, "read_text", side_effect=FileNotFoundError),
              mock.patch.object(vm_agent.subprocess, "run") as run):
            with self.assertRaisesRegex(RuntimeError, "management service is restarting"):
                vm_agent.run_vbox("showvminfo", "openEuler")
        run.assert_not_called()

    def test_stale_pid_cannot_be_mistaken_for_the_managed_service(self):
        with (mock.patch.dict(vm_agent.os.environ, {"VM_AGENT_REQUIRE_MANAGED_SERVICE": "1"}),
              mock.patch.object(Path, "read_text", side_effect=["123", "another-process"]),
              mock.patch.object(vm_agent.subprocess, "run") as run):
            with self.assertRaisesRegex(RuntimeError, "management service is restarting"):
                vm_agent.run_vbox("showvminfo", "openEuler")
        run.assert_not_called()
