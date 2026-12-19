package org.matchlog.audit;
import java.util.*;
import java.util.regex.*;

public class Audit {
    static final Pattern sample = Pattern.compile("^\\d{2}:\\d{2}:\\d{2} \\[10s\\] .+");
    static final Pattern marker = Pattern.compile("^\\d{2}:\\d{2}:\\d{2} \\[[^\\]]*(WORKED|MELTED).*");
    static Set<String> rows(String input) {
        Set<String> result = new HashSet<>();
        for (String s : input.split("\n")) if(sample.matcher(s.trim()).matches()) result.add(s.trim());
        return result;
    }
    public static String check(String previous, String current) {
        Set<String> prior = rows(previous), seen = new HashSet<>();
        int total=0, repeated=0, markers=0, headers=0;
        for (String line : current.split("\n")) {
            String s = line.trim();
            if(s.startsWith("=== GameNet QA Report")) headers++;
            if(marker.matcher(s).matches()) markers++;
            if(!sample.matcher(s).matches()) continue;
            total++;
            if(seen.add(s) && prior.contains(s)) repeated++;
        }
        if(total==0) return "No timed rows found. Paste the full report including its 10s log.";
        if(!previous.trim().isEmpty() && prior.isEmpty()) return "The earlier log has no timed rows. Check the pasted text.";
        return (seen.size()-repeated)+" distinct rows outside the earlier log\n\n"+
            total+" timed rows across "+headers+" report headers\n"+
            (total-seen.size())+" duplicate copies within this batch\n"+
            (prior.isEmpty()?"No earlier report supplied":repeated+" distinct rows also in earlier logs")+"\n"+
            markers+" manual event markers in the input\n\n"+
            (markers==0?"No encounter outcomes marked. ":"Markers are self-reported. ")+
            "Exact text matches only. Dates and match boundaries cannot be verified.";
    }
    public static void main(String[] args) throws Exception {
        System.out.println(check(new String(java.nio.file.Files.readAllBytes(java.nio.file.Paths.get(args[0])), "UTF-8"),
            new String(java.nio.file.Files.readAllBytes(java.nio.file.Paths.get(args[1])), "UTF-8")));
    }
}
