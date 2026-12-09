import ghidra.app.decompiler.DecompInterface;
import ghidra.app.decompiler.DecompileResults;
import ghidra.app.script.GhidraScript;
import ghidra.program.model.listing.Function;
import ghidra.program.model.listing.FunctionIterator;
import java.io.FileWriter;

public class ExportDecompile extends GhidraScript {
    private static String esc(String s) {
        if (s == null) return "";
        return s.replace("\\", "\\\\").replace("\"", "\\\"").replace("\n", "\\n").replace("\r", "");
    }
    @Override
    public void run() throws Exception {
        String[] args = getScriptArgs();
        if (args.length < 1) return;
        DecompInterface ifc = new DecompInterface();
        ifc.openProgram(currentProgram);
        StringBuilder sb = new StringBuilder("[");
        FunctionIterator it = currentProgram.getFunctionManager().getFunctions(true);
        int count = 0;
        while (it.hasNext() && count < 10 && !monitor.isCancelled()) {
            Function f = it.next();
            if (f.isExternal() || f.isThunk()) continue;
            DecompileResults res = ifc.decompileFunction(f, 10, monitor);
            if (res != null && res.decompileCompleted() && res.getDecompiledFunction() != null) {
                String code = res.getDecompiledFunction().getC();
                if (code.length() > 1400) code = code.substring(0, 1400) + "\n/* truncado */";
                if (count > 0) sb.append(",");
                sb.append("{\"funcao\":\"").append(esc(f.getName()))
                  .append("\",\"endereco\":\"0x").append(f.getEntryPoint().toString())
                  .append("\",\"pseudocodigo\":\"").append(esc(code)).append("\"}");
                count++;
            }
        }
        sb.append("]");
        try (FileWriter fw = new FileWriter(args[0])) { fw.write(sb.toString()); }
        ifc.dispose();
    }
}
