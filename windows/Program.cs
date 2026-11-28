using System;
using System.Diagnostics;
using System.Drawing;
using System.IO;
using System.Security.Principal;
using System.Threading;
using System.Threading.Tasks;
using System.Web.Script.Serialization;
using System.Windows.Forms;
using Microsoft.Web.WebView2.Core;

namespace Pigeon.Windows
{
    internal static class Program
    {
        [STAThread]
        private static void Main()
        {
            Application.EnableVisualStyles();
            Application.SetCompatibleTextRenderingDefault(false);
            string user = WindowsIdentity.GetCurrent().User.Value;
            using (var wake = new EventWaitHandle(false, EventResetMode.AutoReset, @"Local\Pigeon.Show." + user, out bool first))
            {
                if (!first) { wake.Set(); return; }
                using (var host = new PigeonHost(wake))
                    Application.Run(host);
            }
        }
    }

    internal sealed class GatewayInfo
    {
        public string @base { get; set; }
        public string session { get; set; }
        public string version { get; set; }
    }

    internal sealed class PigeonHost : ApplicationContext
    {
        internal const string Origin = "http://127.0.0.1:3426";
        internal const string Releases = "https://github.com/loushengtao/levacloud-gateway/releases/latest";
        internal readonly string EnginePath = Path.Combine(AppDomain.CurrentDomain.BaseDirectory, "pigeon-cli.exe");
        internal GatewayInfo Gateway { get; private set; }
        internal CoreWebView2Environment Environment { get; private set; }
        internal bool Quitting { get; private set; }

        private readonly PigeonWindow main;
        private PigeonWindow settings;
        private readonly NotifyIcon tray;
        private readonly ContextMenuStrip menu;
        private readonly Icon icon;
        private readonly RegisteredWaitHandle wake;
        private Process engine;
        private Task<string> engineErrors;

        internal PigeonHost(EventWaitHandle wakeEvent)
        {
            icon = Icon.ExtractAssociatedIcon(Application.ExecutablePath) ?? SystemIcons.Application;
            main = new PigeonWindow(this, false, icon);
            MainForm = main;
            menu = new ContextMenuStrip();
            menu.Items.Add("显示 Pigeon", null, (s,e) => ShowMain());
            menu.Items.Add("设置…", null, (s,e) => ShowSettings());
            menu.Items.Add(new ToolStripSeparator());
            menu.Items.Add("退出 Pigeon", null, (s,e) => ExitThread());
            tray = new NotifyIcon { Text = "Pigeon", Icon = icon, ContextMenuStrip = menu, Visible = true };
            tray.MouseClick += (s,e) => { if (e.Button == MouseButtons.Left) ShowMain(); };
            main.Shown += Start;
            main.Show();
            wake = ThreadPool.RegisterWaitForSingleObject(wakeEvent, (state,timedOut) => OnUi(ShowMain), null, Timeout.Infinite, false);
        }

        private void OnUi(Action action)
        {
            if (!main.IsHandleCreated || main.IsDisposed) return;
            try { main.BeginInvoke(action); } catch (InvalidOperationException) { /* window already closed */ }
        }

        private async void Start(object sender, EventArgs e)
        {
            main.Shown -= Start;
            try
            {
                // A private stdout pipe carries the one-use startup handshake. Closing
                // stdin releases the backend even when this GUI process disappears.
                var psi = new ProcessStartInfo(EnginePath, "--desktop-host") {
                    WorkingDirectory = AppDomain.CurrentDomain.BaseDirectory,
                    UseShellExecute = false, CreateNoWindow = true,
                    RedirectStandardInput = true, RedirectStandardOutput = true, RedirectStandardError = true,
                    StandardOutputEncoding = System.Text.Encoding.UTF8, StandardErrorEncoding = System.Text.Encoding.UTF8
                };
                engine = Process.Start(psi);
                engineErrors = engine.StandardError.ReadToEndAsync();
                var firstLine = engine.StandardOutput.ReadLineAsync();
                if (await Task.WhenAny(firstLine, Task.Delay(20000)) != firstLine)
                    throw new InvalidOperationException("本地网关启动超时。");
                string line = await firstLine;
                if (String.IsNullOrEmpty(line))
                    throw new InvalidOperationException("本地网关启动失败。 " + (await engineErrors).Trim());
                Gateway = new JavaScriptSerializer().Deserialize<GatewayInfo>(line);
                if (Gateway == null || Gateway.@base != Origin || String.IsNullOrEmpty(Gateway.session) || Gateway.session.Length < 32)
                    throw new InvalidOperationException("本地网关启动响应无效。");
                engine.Exited += (s,ev) => OnUi(() => { if (!Quitting) Fail("本地网关已停止，请重新打开 Pigeon。"); });
                engine.EnableRaisingEvents = true;
                string dataDir = Path.Combine(System.Environment.GetFolderPath(System.Environment.SpecialFolder.LocalApplicationData), "Pigeon", "WebView2");
                Environment = await CoreWebView2Environment.CreateAsync(null, dataDir);
                if (!Quitting) await main.AttachBrowser();
            }
            catch (WebView2RuntimeNotFoundException)
            {
                if (!Quitting && MessageBox.Show("请安装 Microsoft Edge WebView2 Runtime，再打开 Pigeon。现在打开微软下载页？", "Pigeon", MessageBoxButtons.YesNo, MessageBoxIcon.Information) == DialogResult.Yes)
                    OpenExternal("https://developer.microsoft.com/microsoft-edge/webview2/#download");
                ExitThread();
            }
            catch (Exception ex) { if (!Quitting) Fail(ex.Message); }
        }

        private void Fail(string message) { MessageBox.Show(message, "Pigeon", MessageBoxButtons.OK, MessageBoxIcon.Error); ExitThread(); }
        internal static void OpenExternal(string url) { Process.Start(new ProcessStartInfo(url) { UseShellExecute = true }); }
        internal void ShowMain() { if (!Quitting) main.Reveal(); }
        internal void ManageAccess()
        {
            settings?.Hide(); ShowMain(); main.NotifyPage("pigeon-manage-access");
        }
        internal async void ShowSettings()
        {
            if (Quitting || Environment == null) return;
            if (settings != null) { settings.Reveal(); return; }
            settings = new PigeonWindow(this, true, icon);
            settings.Reveal();
            try { await settings.AttachBrowser(); }
            catch (Exception ex) { if (!Quitting) { settings.Dispose(); settings = null; MessageBox.Show(ex.Message, "Pigeon 设置"); } }
        }
        internal void PreferencesChanged() { main.NotifyPage("pigeon-show"); }

        protected override void ExitThreadCore()
        {
            if (Quitting) return;
            Quitting = true;
            wake?.Unregister(null);
            tray.Visible = false;
            tray.Dispose(); menu.Dispose();
            main.SaveBounds(); settings?.SaveBounds();
            settings?.Dispose();
            if (engine != null)
            {
                try { engine.StandardInput.Close(); if (!engine.WaitForExit(5000)) engine.Kill(); }
                catch (InvalidOperationException) { /* already stopped */ }
                engine.Dispose();
            }
            icon.Dispose();
            base.ExitThreadCore();
        }
    }
}
