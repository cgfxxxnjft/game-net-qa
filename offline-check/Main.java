package org.matchlog.audit;
import android.app.Activity;
import android.os.Bundle;
import android.widget.*;
import android.view.*;
import android.graphics.drawable.GradientDrawable;

public class Main extends Activity {
    LinearLayout body;
    int dp(int value){ return Math.round(value*getResources().getDisplayMetrics().density); }
    void add(View view){
        LinearLayout.LayoutParams lp=new LinearLayout.LayoutParams(-1,-2);
        lp.bottomMargin=dp(14);
        body.addView(view,lp);
    }
    TextView label(String s,int size){
        TextView v=new TextView(this);
        v.setTextColor(0xff163642); v.setText(s); v.setTextSize(size);
        add(v); return v;
    }
    EditText input(String name){
        EditText e=new EditText(this);
        e.setHint(name); e.setGravity(Gravity.TOP); e.setTextSize(15);
        e.setTextColor(0xff163642); e.setHintTextColor(0xff496474);
        e.setLines(4); e.setSaveEnabled(false);
        e.setInputType(0x000a0001);
        e.setImportantForAutofill(View.IMPORTANT_FOR_AUTOFILL_NO);
        GradientDrawable g=new GradientDrawable();
        g.setColor(0xffffffff); g.setCornerRadius(dp(12)); g.setStroke(dp(1),0xffa2bec4);
        e.setBackground(g); e.setPadding(dp(12),dp(12),dp(12),dp(12));
        add(e); return e;
    }
    public void onCreate(Bundle b){
        super.onCreate(b);
        ScrollView scroll=new ScrollView(this);
        scroll.setBackgroundColor(0xffeff6f6);
        scroll.setFitsSystemWindows(true);
        body=new LinearLayout(this); body.setOrientation(LinearLayout.VERTICAL);
        body.setPadding(dp(22),dp(42),dp(22),dp(48));
        body.setFocusableInTouchMode(true);
        scroll.addView(body); setContentView(scroll);
        label("OFFLINE    /    REPORT REVIEW",12);
        label("Match Log Check",29);
        label("Compare reports from the same device and day. Paste multiple reports together if needed. Nothing is uploaded or saved. Rotating clears the form.",15);
        EditText a=input("Earlier reports (optional)");
        EditText c=input("Reports to check");
        TextView result=label("",16);
        result.setVisibility(View.GONE);
        android.text.TextWatcher invalidate=new android.text.TextWatcher(){
            public void beforeTextChanged(CharSequence s,int start,int count,int after){}
            public void onTextChanged(CharSequence s,int start,int before,int count){result.setVisibility(View.GONE);}
            public void afterTextChanged(android.text.Editable s){}
        };
        a.addTextChangedListener(invalidate); c.addTextChangedListener(invalidate);
        Button go=new Button(this); go.setText("Check for overlap");
        go.setBackgroundTintList(android.content.res.ColorStateList.valueOf(0xff00695c));
        go.setTextColor(0xffffffff); add(go);
        go.setOnClickListener(v->{
            result.setText(Audit.check(a.getText().toString(),c.getText().toString()));
            result.setVisibility(View.VISIBLE);
            scroll.post(()->scroll.fullScroll(View.FOCUS_DOWN));
        });
        Button clear=new Button(this); clear.setText("Clear reports"); add(clear);
        clear.setOnClickListener(v->{a.setText(""); c.setText("");result.setVisibility(View.GONE);});
    }
}
