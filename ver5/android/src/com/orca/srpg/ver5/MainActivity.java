package com.orca.srpg.ver5;

import android.app.Activity;
import android.app.AlertDialog;
import android.content.Intent;
import android.content.SharedPreferences;
import android.content.pm.ActivityInfo;
import android.content.res.AssetFileDescriptor;
import android.graphics.Color;
import android.graphics.Insets;
import android.graphics.Typeface;
import android.os.Build;
import android.os.SystemClock;
import android.view.DisplayCutout;
import android.view.Gravity;
import android.view.WindowInsets;
import android.media.AudioManager;
import android.net.Uri;
import android.os.Bundle;
import android.text.InputType;
import android.util.Log;
import android.view.KeyEvent;
import android.view.MotionEvent;
import android.view.View;
import android.view.WindowManager;
import android.widget.EditText;
import android.widget.LinearLayout;
import android.widget.TextView;
import com.orca.srpg.mobile.BootProgress;
import com.orca.srpg.mobile.Mobile;
import com.orca.srpg.mobile.PlatformBridge;
import com.orca.srpg.mobile.EbitenView;
import com.orca.srpg.ebitenmobileview.Ebitenmobileview;
import java.io.File;
import java.io.FileInputStream;
import java.io.FileOutputStream;
import java.io.IOException;
import java.nio.charset.StandardCharsets;
import java.util.HashSet;
import java.util.Set;
import java.util.zip.ZipEntry;
import java.util.zip.ZipInputStream;

public final class MainActivity extends Activity {
    private EbitenView gameView;
    private boolean resumed;
    private boolean crashReported;

    @Override public void onCreate(Bundle state) {
        super.onCreate(state);
        setVolumeControlStream(AudioManager.STREAM_MUSIC);
        getWindow().addFlags(WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON);
        if (Build.VERSION.SDK_INT >= 28) {
            WindowManager.LayoutParams lp = getWindow().getAttributes();
            lp.layoutInDisplayCutoutMode = WindowManager.LayoutParams.LAYOUT_IN_DISPLAY_CUTOUT_MODE_SHORT_EDGES;
            getWindow().setAttributes(lp);
        }
        applyOrientation(getSharedPreferences("srpg", MODE_PRIVATE).getString("orientation", ""));
        immersive();
        LinearLayout box = new LinearLayout(this);
        box.setOrientation(LinearLayout.VERTICAL);
        box.setGravity(Gravity.CENTER);
        box.setBackgroundColor(Color.rgb(22, 18, 15));
        TextView loading = new TextView(this);
        loading.setText("불러오는 중…");
        loading.setTextSize(24);
        loading.setTypeface(null, Typeface.BOLD);
        loading.setTextColor(Color.rgb(232, 215, 180));
        loading.setGravity(Gravity.CENTER);
        TextView stageView = new TextView(this);
        stageView.setText("에셋 확인 중…");
        stageView.setTextSize(14);
        stageView.setTextColor(Color.rgb(184, 168, 140));
        stageView.setGravity(Gravity.CENTER);
        stageView.setPadding(0, 20, 0, 0);
        box.addView(loading);
        box.addView(stageView);
        setContentView(box);
        final BootProgress progress = label -> runOnUiThread(() -> {
            if (!isFinishing() && !isDestroyed()) stageView.setText(label);
        });
        new Thread(() -> {
            try {
                long unpackStart = SystemClock.elapsedRealtime();
                boolean coldUnpack = false;
                try (AssetFileDescriptor afd = getAssets().openFd("assets.dat")) {
                    Mobile.setAPKPack(getApplicationInfo().sourceDir, afd.getStartOffset(), afd.getLength());
                } catch (IOException fallback) {
                    coldUnpack = unpackAssets(progress);
                }
                long unpackMs = SystemClock.elapsedRealtime() - unpackStart;
                String device = Build.MANUFACTURER + " " + Build.MODEL + " (API " + Build.VERSION.SDK_INT + ")";
                Mobile.setBootInfo(device, unpackMs, coldUnpack);
                Mobile.setBridge(new PlatformBridge() {
                    @Override public void openTextInput(long reqID, String title, String initial, boolean masked) {
                        runOnUiThread(() -> showTextInputDialog(reqID, title, initial, masked));
                    }

                    @Override public void openURL(String url) {
                        runOnUiThread(() -> startActivity(new Intent(Intent.ACTION_VIEW, Uri.parse(url))));
                    }

                    @Override public void setOrientation(String mode) {
                        getSharedPreferences("srpg", MODE_PRIVATE).edit().putString("orientation", mode).apply();
                        runOnUiThread(() -> applyOrientation(mode));
                    }
                });
                Mobile.startWithProgress(getFilesDir().getAbsolutePath(), java.util.TimeZone.getDefault().getID(), progress);
                runOnUiThread(() -> {
                    if (isFinishing() || isDestroyed()) return;
                    gameView = new EbitenView(this) {
                        @Override protected void onErrorOnGameUpdate(Exception error) {
                            showError(error);
                        }

                        // A system gesture (three-finger screenshot swipe, …) cancels the touches, and
                        // EbitenView ignores ACTION_CANCEL, so the fingers would stay down forever.
                        @Override public boolean onTouchEvent(MotionEvent e) {
                            if (e.getActionMasked() != MotionEvent.ACTION_CANCEL) return super.onTouchEvent(e);
                            for (int i = 0; i < e.getPointerCount(); i++) {
                                Ebitenmobileview.updateTouchesOnAndroid(MotionEvent.ACTION_UP, e.getPointerId(i), 0, 0);
                            }
                            return true;
                        }
                    };
                    gameView.setOnApplyWindowInsetsListener((v, insets) -> {
                        reportSafeArea(insets);
                        return insets;
                    });
                    setContentView(gameView);
                    Mobile.markViewAttached();
                    gameView.requestApplyInsets();
                    if (resumed) gameView.resumeGame();
                    else gameView.suspendGame();
                });
            } catch (Exception error) {
                runOnUiThread(() -> showError(error));
            }
        }, "srpg-load").start();
    }

    private boolean unpackAssets(BootProgress progress) throws IOException {
        String revision;
        try (java.io.InputStream in = getAssets().open("runtime.sha256")) {
            byte[] bytes = new byte[64];
            int n = 0, count;
            while (n < bytes.length && (count = in.read(bytes, n, bytes.length - n)) > 0) n += count;
            revision = new String(bytes, 0, n, StandardCharsets.US_ASCII);
        }
        File root = new File(getFilesDir(), "runtime");
        File marker = new File(root, ".revision-v2");
        if (marker.isFile()) {
            try (FileInputStream in = new FileInputStream(marker)) {
                byte[] bytes = new byte[64];
                if (in.read(bytes) == 64 && revision.equals(new String(bytes, StandardCharsets.US_ASCII))) return false;
            }
        }
        progress.onStep("에셋 압축 해제 중…");
        if (!root.isDirectory() && !root.mkdirs()) throw new IOException("Cannot create runtime directory");
        String prefix = root.getCanonicalPath() + File.separator;
        Set<String> bundledFiles = new HashSet<>();
        int extracted = 0;
        try (ZipInputStream zip = new ZipInputStream(getAssets().open("runtime.zip"))) {
            ZipEntry entry;
            byte[] buffer = new byte[65536];
            while ((entry = zip.getNextEntry()) != null) {
                File target = new File(root, entry.getName());
                if (!target.getCanonicalPath().startsWith(prefix)) throw new IOException("Invalid asset path");
                File parent = target.getParentFile();
                if (!parent.isDirectory() && !parent.mkdirs()) throw new IOException("Cannot create asset directory");
                if (!entry.isDirectory()) {
                    bundledFiles.add(entry.getName());
                    try (FileOutputStream out = new FileOutputStream(target)) {
                        int count;
                        while ((count = zip.read(buffer)) != -1) out.write(buffer, 0, count);
                    }
                    extracted++;
                    if (extracted % 40 == 0) {
                        progress.onStep("에셋 압축 해제 중… (" + extracted + "개)");
                    }
                }
                zip.closeEntry();
            }
        }
        progress.onStep("이전 에셋 정리 중…");
        removeStaleFiles(root, "", bundledFiles);
        try (FileOutputStream out = new FileOutputStream(marker)) {
            out.write(revision.getBytes(StandardCharsets.US_ASCII));
        }
        return true;
    }

    private void removeStaleFiles(File dir, String path, Set<String> bundledFiles) throws IOException {
        File[] children = dir.listFiles();
        if (children == null) throw new IOException("Cannot list runtime directory: " + dir);
        for (File child : children) {
            String name = path + child.getName();
            if (child.isDirectory()) {
                removeStaleFiles(child, name + "/", bundledFiles);
            } else if (!name.equals(".revision-v2") && !bundledFiles.contains(name) && !child.delete()) {
                throw new IOException("Cannot remove old runtime asset: " + child);
            }
        }
    }

    private void showTextInputDialog(long reqID, String title, String initial, boolean masked) {
        if (isFinishing() || isDestroyed()) {
            Mobile.submitTextInput(reqID, false, "");
            return;
        }
        EditText input = new EditText(this);
        if (masked) {
            input.setSingleLine(true);
            input.setInputType(InputType.TYPE_CLASS_TEXT | InputType.TYPE_TEXT_VARIATION_PASSWORD);
        } else {
            input.setSingleLine(false);
            input.setMaxLines(5);
            input.setInputType(InputType.TYPE_CLASS_TEXT | InputType.TYPE_TEXT_FLAG_MULTI_LINE);
        }
        if (initial != null) {
            input.setText(initial);
            input.setSelection(initial.length());
        }
        AlertDialog dialog = new AlertDialog.Builder(this)
            .setTitle(title)
            .setView(input)
            .setPositiveButton("확인", (d, w) -> Mobile.submitTextInput(reqID, true, input.getText().toString()))
            .setNegativeButton("취소", (d, w) -> Mobile.submitTextInput(reqID, false, ""))
            .setOnCancelListener(d -> Mobile.submitTextInput(reqID, false, ""))
            .create();
        dialog.setOnShowListener(d -> {
            input.requestFocus();
            if (dialog.getWindow() != null) {
                dialog.getWindow().setSoftInputMode(WindowManager.LayoutParams.SOFT_INPUT_STATE_ALWAYS_VISIBLE);
            }
        });
        dialog.show();
    }

    @Override protected void onNewIntent(Intent intent) {
        super.onNewIntent(intent);
        setIntent(intent);
        handleOAuthIntent(intent);
    }

    private void handleOAuthIntent(Intent intent) {
        if (intent == null) return;
        Uri data = intent.getData();
        if (data == null || !"com.orca.srpg.ver5".equals(data.getScheme())) return;
        String err = data.getQueryParameter("error");
        if (err != null && !err.isEmpty()) {
            Mobile.submitOAuthCode("", "Google 로그인 취소: " + err);
            return;
        }
        String code = data.getQueryParameter("code");
        if (code != null && !code.isEmpty()) {
            Mobile.submitOAuthCode(code, "");
        }
    }

    private void showError(Exception error) {
        Log.e("SRPG", "Game initialization/update failed", error);
        if (isFinishing() || isDestroyed()) return;
        String detail = errorDetail(error);
        AlertDialog dialog = new AlertDialog.Builder(this)
            .setTitle("실행 오류")
            .setMessage("오류 리포트를 자동 전송하는 중…\n\n" + detail)
            .setPositiveButton("닫기", (d, which) -> finish())
            .create();
        dialog.show();
        if (crashReported) return;
        crashReported = true;
        new Thread(() -> {
            String status;
            try {
                long id = Mobile.reportCrash(detail);
                status = "오류 리포트가 자동 전송되었습니다 (#" + id + ")";
            } catch (Exception uploadErr) {
                Log.e("SRPG", "Failed to auto-upload crash report", uploadErr);
                status = "오류 리포트 자동 전송에 실패했습니다.";
            }
            final String finalStatus = status;
            runOnUiThread(() -> {
                if (!isFinishing() && !isDestroyed() && dialog.isShowing()) {
                    dialog.setMessage(finalStatus + "\n\n" + detail);
                }
            });
        }, "srpg-crash-report").start();
    }

    private static String errorDetail(Exception error) {
        String s = error.toString();
        if (s != null && s.contains("goroutine ")) return s;
        String trace = Log.getStackTraceString(error);
        return (trace != null && !trace.isEmpty()) ? trace : String.valueOf(error);
    }

    // "" landscape, "portrait", "auto" (all four ways, unless the user locked rotation).
    private void applyOrientation(String mode) {
        int o = ActivityInfo.SCREEN_ORIENTATION_SENSOR_LANDSCAPE;
        if ("portrait".equals(mode)) o = ActivityInfo.SCREEN_ORIENTATION_SENSOR_PORTRAIT;
        else if ("auto".equals(mode)) o = ActivityInfo.SCREEN_ORIENTATION_FULL_USER;
        setRequestedOrientation(o);
    }

    // The bottom's cutout or home-gesture edge, in device pixels. The other edges report none: the panels stand
    // 12 px from the screen there whatever the camera hole or the back-gesture strip, so they never float off the wall.
    private void reportSafeArea(WindowInsets insets) {
        int l = 0, t = 0, r = 0, b = 0;
        if (Build.VERSION.SDK_INT >= 28) {
            DisplayCutout c = insets.getDisplayCutout();
            if (c != null) {
                l = c.getSafeInsetLeft();
                t = c.getSafeInsetTop();
                r = c.getSafeInsetRight();
                b = c.getSafeInsetBottom();
            }
        }
        if (Build.VERSION.SDK_INT >= 29) {
            Insets g = insets.getMandatorySystemGestureInsets();
            l = Math.max(l, g.left);
            t = Math.max(t, g.top);
            r = Math.max(r, g.right);
            b = Math.max(b, g.bottom);
        }
        Mobile.setSafeArea(0, 0, 0, b);
    }

    private void immersive() {
        getWindow().getDecorView().setSystemUiVisibility(View.SYSTEM_UI_FLAG_FULLSCREEN
            | View.SYSTEM_UI_FLAG_HIDE_NAVIGATION | View.SYSTEM_UI_FLAG_IMMERSIVE_STICKY
            | View.SYSTEM_UI_FLAG_LAYOUT_FULLSCREEN | View.SYSTEM_UI_FLAG_LAYOUT_HIDE_NAVIGATION
            | View.SYSTEM_UI_FLAG_LAYOUT_STABLE);
    }

    @Override public void onWindowFocusChanged(boolean focused) {
        super.onWindowFocusChanged(focused);
        if (focused) immersive();
    }

    @Override protected void onPause() {
        resumed = false;
        if (gameView != null) gameView.suspendGame();
        super.onPause();
    }

    @Override protected void onResume() {
        super.onResume();
        resumed = true;
        if (gameView != null) gameView.resumeGame();
        immersive();
    }

    @Override public void onBackPressed() {
        if (gameView != null) Mobile.back();
        else super.onBackPressed();
    }

    @Override public boolean dispatchKeyEvent(KeyEvent event) {
        // EbitenView consumes key events, including Back, before Activity handles them.
        if (event.getKeyCode() == KeyEvent.KEYCODE_BACK && gameView != null) {
            if (event.getAction() == KeyEvent.ACTION_DOWN && event.getRepeatCount() == 0) Mobile.back();
            return true;
        }
        // EbitenView also swallows the volume keys; leave them to the window so they change the volume.
        switch (event.getKeyCode()) {
            case KeyEvent.KEYCODE_VOLUME_UP:
            case KeyEvent.KEYCODE_VOLUME_DOWN:
            case KeyEvent.KEYCODE_VOLUME_MUTE:
                return false;
        }
        return super.dispatchKeyEvent(event);
    }
}
