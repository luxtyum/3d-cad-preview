// SPDX-License-Identifier: MIT
// Copyright (c) 2026 LUXTYUM (luxtyum.si)
package si.luxtyum.cadpreview;

import android.app.Activity;
import android.content.ActivityNotFoundException;
import android.content.Intent;
import android.database.Cursor;
import android.graphics.Insets;
import android.net.Uri;
import android.os.Build;
import android.os.Bundle;
import android.provider.OpenableColumns;
import android.view.WindowInsets;
import android.webkit.RenderProcessGoneDetail;
import android.webkit.ValueCallback;
import android.webkit.WebChromeClient;
import android.webkit.WebResourceRequest;
import android.webkit.WebResourceResponse;
import android.webkit.WebSettings;
import android.webkit.WebView;
import android.webkit.WebViewClient;
import android.widget.FrameLayout;
import java.io.ByteArrayInputStream;
import java.io.IOException;
import java.io.InputStream;
import java.util.Collections;
import org.json.JSONObject;

/**
 * Ovojnica za predogled v WebAssembly (web/, splet.go). Vse strani in odprto datoteko streže
 * sama aplikacija; dovoljenja za omrežje nima.
 */
public class Pregledovalnik extends Activity {
    private static final String GOSTITELJ = "appassets.androidplatform.net"; // rezervirano ime za vsebino aplikacij
    private static final String KOREN = "https://" + GOSTITELJ + "/";
    private static final int IZBIRA = 1;

    private WebView splet;
    private ValueCallback<Uri[]> izbira;
    private boolean nalozeno;
    private Uri caka;          // datoteka, ki čaka, da se stran naloži
    private volatile Uri odprta; // datoteka na KOREN/odprto/<n>
    private int stevec;

    @Override
    protected void onCreate(Bundle stanje) {
        super.onCreate(stanje);
        FrameLayout okvir = new FrameLayout(this);
        okvir.setBackgroundColor(getColor(R.color.navy));
        okvir.setOnApplyWindowInsetsListener((v, i) -> {
            if (Build.VERSION.SDK_INT >= 30) {
                Insets r = i.getInsets(WindowInsets.Type.systemBars() | WindowInsets.Type.displayCutout());
                v.setPadding(r.left, r.top, r.right, r.bottom);
                return WindowInsets.CONSUMED;
            }
            v.setPadding(i.getSystemWindowInsetLeft(), i.getSystemWindowInsetTop(),
                    i.getSystemWindowInsetRight(), i.getSystemWindowInsetBottom());
            return i.consumeSystemWindowInsets();
        });
        setContentView(okvir);
        if (stanje == null) caka = izNamena(getIntent());
        pripravi(okvir);
    }

    private void pripravi(FrameLayout okvir) {
        splet = new WebView(this);
        splet.setBackgroundColor(getColor(R.color.navy));
        WebSettings n = splet.getSettings();
        n.setJavaScriptEnabled(true);
        n.setDomStorageEnabled(true); // izbrani jezik
        n.setAllowFileAccess(false);
        n.setAllowContentAccess(false);
        n.setTextZoom(100);
        splet.setWebViewClient(new Odjemalec());
        splet.setWebChromeClient(new WebChromeClient() {
            @Override
            public boolean onShowFileChooser(WebView v, ValueCallback<Uri[]> odgovor, FileChooserParams p) {
                if (izbira != null) izbira.onReceiveValue(null);
                izbira = odgovor;
                // Vse vrste: Android končnic CAD večinoma ne pozna.
                Intent i = new Intent(Intent.ACTION_OPEN_DOCUMENT).addCategory(Intent.CATEGORY_OPENABLE).setType("*/*");
                try {
                    startActivityForResult(i, IZBIRA);
                } catch (ActivityNotFoundException e) {
                    izbira = null;
                    return false;
                }
                return true;
            }
        });
        okvir.addView(splet);
        splet.loadUrl(KOREN + "index.html");
    }

    @Override
    protected void onNewIntent(Intent i) {
        super.onNewIntent(i);
        setIntent(i);
        Uri u = izNamena(i);
        if (u != null) odpri(u);
    }

    @Override
    protected void onActivityResult(int zahteva, int izid, Intent i) {
        if (zahteva != IZBIRA || izbira == null) return;
        ValueCallback<Uri[]> odgovor = izbira;
        izbira = null;
        // Datoteko bere aplikacija sama (kot pri »Odpri s«), zato vnosno polje ostane prazno.
        odgovor.onReceiveValue(null);
        if (izid == RESULT_OK && i != null && i.getData() != null) odpri(i.getData());
    }

    @Override
    protected void onDestroy() {
        splet.destroy();
        super.onDestroy();
    }

    @SuppressWarnings("deprecation")
    private static Uri izNamena(Intent i) {
        if (i == null || i.getAction() == null) return null;
        Uri u = null;
        if (Intent.ACTION_VIEW.equals(i.getAction())) u = i.getData();
        else if (Intent.ACTION_SEND.equals(i.getAction())) u = i.getParcelableExtra(Intent.EXTRA_STREAM);
        // Samo content:. S file: bi druga aplikacija lahko pokazala na naše zasebne datoteke.
        return u != null && "content".equals(u.getScheme()) ? u : null;
    }

    private void odpri(Uri u) {
        if (!nalozeno) {
            caka = u;
            return;
        }
        odprta = u;
        String naslov = KOREN + "odprto/" + ++stevec;
        splet.evaluateJavascript("cadpOdpri(" + JSONObject.quote(ime(u)) + "," + JSONObject.quote(naslov) + ")", null);
    }

    private String ime(Uri u) {
        try (Cursor c = getContentResolver().query(u, new String[] {OpenableColumns.DISPLAY_NAME}, null, null, null)) {
            if (c != null && c.moveToFirst() && c.getString(0) != null) return c.getString(0);
        } catch (RuntimeException e) {
            // ponudnik imena ne pove; zadošča zadnji del naslova
        }
        String s = u.getLastPathSegment();
        return s == null ? "CAD" : s.substring(s.lastIndexOf('/') + 1);
    }

    private static WebResourceResponse odgovor(int koda, String opis, String vrsta, InputStream vsebina) {
        return new WebResourceResponse(vrsta, vrsta.startsWith("text/") ? "utf-8" : null, koda, opis,
                Collections.singletonMap("Cache-Control", "no-store"), vsebina);
    }

    private static String vrsta(String p) {
        if (p.endsWith(".html")) return "text/html";
        if (p.endsWith(".js")) return "text/javascript";
        if (p.endsWith(".txt")) return "text/plain";
        if (p.endsWith(".ttf")) return "font/ttf";
        if (p.endsWith(".png")) return "image/png";
        if (p.endsWith(".wasm")) return "application/wasm";
        return "application/octet-stream";
    }

    private class Odjemalec extends WebViewClient {
        @Override
        public WebResourceResponse shouldInterceptRequest(WebView v, WebResourceRequest z) {
            Uri u = z.getUrl();
            if (!"https".equals(u.getScheme())) return null; // blob: in data:
            String p = u.getPath() == null ? "" : u.getPath().substring(1);
            try {
                if (!GOSTITELJ.equals(u.getHost())) throw new IOException("tuj naslov");
                if (p.startsWith("odprto/")) {
                    InputStream d = odprta == null ? null : getContentResolver().openInputStream(odprta);
                    if (d == null) throw new IOException("ni datoteke");
                    return odgovor(200, "OK", "application/octet-stream", d);
                }
                return odgovor(200, "OK", vrsta(p), getAssets().open(p));
            } catch (IOException | RuntimeException e) { // tudi SecurityException ponudnika
                return odgovor(404, "Not Found", "text/plain", new ByteArrayInputStream(new byte[0]));
            }
        }

        @Override
        public boolean shouldOverrideUrlLoading(WebView v, WebResourceRequest z) {
            if (GOSTITELJ.equals(z.getUrl().getHost())) return false;
            try { // zunanje povezave odpre brskalnik
                startActivity(new Intent(Intent.ACTION_VIEW, z.getUrl()));
            } catch (ActivityNotFoundException e) {
                // brez brskalnika
            }
            return true;
        }

        @Override
        public void onPageFinished(WebView v, String naslov) {
            nalozeno = naslov.startsWith(KOREN + "index.html"); // tudi ?gpe=0
            if (nalozeno && caka != null) {
                Uri u = caka;
                caka = null;
                odpri(u);
            }
        }

        @Override
        public boolean onRenderProcessGone(WebView v, RenderProcessGoneDetail d) {
            // Zmanjkalo je pomnilnika (prevelik model): namesto sesutja se stran naloži znova.
            FrameLayout okvir = (FrameLayout) v.getParent();
            okvir.removeView(v);
            v.destroy();
            nalozeno = false;
            pripravi(okvir);
            android.widget.Toast.makeText(Pregledovalnik.this, "3D CAD Preview: out of memory", android.widget.Toast.LENGTH_LONG).show();
            return true;
        }
    }

    @Override
    public void onBackPressed() {
        if (splet.canGoBack()) { // z licenc nazaj na predogled
            splet.goBack();
            return;
        }
        // najprej zapre meni
        splet.evaluateJavascript("cadpNazaj()", r -> { if (!"true".equals(r)) finish(); });
    }
}
