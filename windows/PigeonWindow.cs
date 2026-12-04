using System;
using System.Collections.Generic;
using System.Drawing;
using System.IO;
using System.Threading.Tasks;
using System.Web.Script.Serialization;
using System.Windows.Forms;
using Microsoft.Win32;
using Microsoft.Web.WebView2.Core;
using Microsoft.Web.WebView2.WinForms;

namespace Pigeon.Windows
{
    internal sealed class PigeonWindow : Form
    {
        private readonly PigeonHost host;
        private readonly bool isSettings;
        private readonly WebView2 browser = new WebView2 { Dock = DockStyle.Fill };
        private readonly JavaScriptSerializer json = new JavaScriptSerializer();
        private readonly string boundsKey;
        private bool ready, shownToPage;

        internal PigeonWindow(PigeonHost host, bool settings, Icon icon)
        {
            this.host = host; isSettings = settings;
            boundsKey = @"Software\Levacloud\Pigeon\Windows\" + (settings ? "Settings" : "Main");
            Text = settings ? "Pigeon 设置" : "Pigeon"; Icon = icon;
            AutoScaleMode = AutoScaleMode.Dpi;
            ClientSize = settings ? new Size(765, 500) : new Size(455, 520);
            MinimumSize = settings ? new Size(445, 355) : new Size(355, 260);
            StartPosition = FormStartPosition.CenterScreen;
            RestoreBoundsFromRegistry();
            Controls.Add(browser);
            ResizeEnd += (s,e) => SaveBounds();
            VisibleChanged += (s,e) => UpdateVisibility();
            Resize += (s,e) => UpdateVisibility();
        }

        private bool IsLocal(string value)
        {
            return Uri.TryCreate(value, UriKind.Absolute, out var u)
                && u.Scheme == "http" && u.Host == "127.0.0.1" && u.Port == 3426
                && u.UserInfo.Length == 0 && u.AbsolutePath == "/";
        }

        internal async Task AttachBrowser()
        {
            await browser.EnsureCoreWebView2Async(host.Environment);
            if (IsDisposed || host.Quitting) return;
            var core = browser.CoreWebView2;
            core.Settings.AreDevToolsEnabled = false;
            core.Settings.AreHostObjectsAllowed = false;
            core.Settings.AreDefaultContextMenusEnabled = false;
            core.Settings.IsStatusBarEnabled = false;
            core.Settings.IsWebMessageEnabled = true;
            core.NavigationStarting += (s,e) => { if (!IsLocal(e.Uri)) e.Cancel = true; };
            core.NewWindowRequested += (s,e) => { e.Handled = true; };
            core.PermissionRequested += (s,e) => { e.State = CoreWebView2PermissionState.Deny; };
            core.WebMessageReceived += Receive;
            core.NavigationCompleted += (s,e) => { ready = e.IsSuccess; shownToPage = false; UpdateVisibility(); };
            var data = new {
                pigeonSession = host.Gateway.session, pigeonSeparateSettings = isSettings,
                pigeonPlatform = "windows", pigeonBundleVersion = new { version = host.Gateway.version, build = 12 },
                pigeonCLICommand = "& '" + host.EnginePath.Replace("'", "''") + "' claude"
            };
            string boot = "if (self === top && location.origin === 'http://127.0.0.1:3426' && location.pathname === '/') { Object.assign(window," + json.Serialize(data) + "); }";
            await core.AddScriptToExecuteOnDocumentCreatedAsync(boot);
            if (!IsDisposed && !host.Quitting) core.Navigate(PigeonHost.Origin + "/");
        }

        private void Receive(object sender, CoreWebView2WebMessageReceivedEventArgs e)
        {
            if (!IsLocal(e.Source) || host.Quitting) return;
            Dictionary<string,object> m;
            try { m = json.Deserialize<Dictionary<string,object>>(e.WebMessageAsJson); }
            catch (ArgumentException) { return; }
            if (m == null) return;
            if (!isSettings && Flag(m,"openSettings")) host.ShowSettings();
            else if (isSettings && Flag(m,"closeSettings")) Hide();
            else if (isSettings && Flag(m,"manageAccess")) host.ManageAccess();
            else if (isSettings && Flag(m,"openReleases")) PigeonHost.OpenExternal(PigeonHost.Releases);
            else if (isSettings && Flag(m,"preferencesSaved")) host.PreferencesChanged();
            else if (!isSettings && Flag(m,"close")) Hide();
        }
        private static bool Flag(Dictionary<string,object> m, string k) { return m.TryGetValue(k,out var v) && v is bool && (bool)v; }

        protected override void OnFormClosing(FormClosingEventArgs e)
        {
            SaveBounds();
            if (!host.Quitting && e.CloseReason == CloseReason.UserClosing) { e.Cancel = true; Hide(); }
            base.OnFormClosing(e);
        }
        internal async void NotifyPage(string name)
        {
            if (!ready || IsDisposed || host.Quitting) return;
            try { await browser.ExecuteScriptAsync("window.dispatchEvent(new Event(" + json.Serialize(name) + "))"); }
            catch (InvalidOperationException) { /* WebView shutting down */ }
        }
        private void UpdateVisibility()
        {
            bool visible = Visible && WindowState != FormWindowState.Minimized;
            if (!ready || visible == shownToPage) return;
            shownToPage = visible;
            NotifyPage(visible ? "pigeon-show" : "pigeon-hide");
        }

        internal void Reveal()
        {
            Show();
            if (WindowState == FormWindowState.Minimized) WindowState = FormWindowState.Normal;
            BringToFront(); Activate();
        }
        private void RestoreBoundsFromRegistry()
        {
            using (var k = Registry.CurrentUser.OpenSubKey(boundsKey))
            {
                if (k == null || !(k.GetValue("X") is int x) || !(k.GetValue("Y") is int y)
                    || !(k.GetValue("Width") is int w) || !(k.GetValue("Height") is int h)) return;
                var bounds = new Rectangle(x, y, Math.Max(w, MinimumSize.Width), Math.Max(h, MinimumSize.Height));
                var area = Screen.FromRectangle(bounds).WorkingArea;
                if (Rectangle.Intersect(new Rectangle(x,y,bounds.Width,30),area).Width < 70 || y < area.Top || y >= area.Bottom-20) return;
                StartPosition = FormStartPosition.Manual;
                Bounds = new Rectangle(x,y,Math.Min(bounds.Width,area.Width),Math.Min(bounds.Height,area.Height));
            }
        }
        internal void SaveBounds()
        {
            if (!IsHandleCreated || IsDisposed || WindowState != FormWindowState.Normal) return;
            using (var k = Registry.CurrentUser.CreateSubKey(boundsKey))
            {
                k.SetValue("X",Left);k.SetValue("Y",Top);k.SetValue("Width",Width);k.SetValue("Height",Height);
            }
        }
    }
}
