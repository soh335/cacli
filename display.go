package cacli

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"image"
	_ "image/jpeg"
	"image/png"
	"io"
	"os"
	"os/exec"
	"strings"
	"text/tabwriter"

	geminidataanalyticspb "cloud.google.com/go/geminidataanalytics/apiv1beta/geminidataanalyticspb"
)

func printMessage(msg *geminidataanalyticspb.Message) {
	sysMsg := msg.GetSystemMessage()
	if sysMsg == nil {
		return
	}

	switch k := sysMsg.Kind.(type) {
	case *geminidataanalyticspb.SystemMessage_Text:
		text := k.Text
		switch text.GetTextType() {
		case geminidataanalyticspb.TextMessage_THOUGHT:
			fmt.Printf("[Thought] %s\n", strings.Join(text.GetParts(), ""))
		case geminidataanalyticspb.TextMessage_PROGRESS:
			fmt.Printf("[Progress] %s\n", strings.Join(text.GetParts(), ""))
		case geminidataanalyticspb.TextMessage_FINAL_RESPONSE:
			fmt.Println(strings.Join(text.GetParts(), ""))
		default:
			fmt.Println(strings.Join(text.GetParts(), ""))
		}

	case *geminidataanalyticspb.SystemMessage_Data:
		data := k.Data
		switch d := data.Kind.(type) {
		case *geminidataanalyticspb.DataMessage_GeneratedSql:
			fmt.Printf("[SQL]\n%s\n", d.GeneratedSql)
		case *geminidataanalyticspb.DataMessage_Result:
			result := d.Result
			w := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)

			var colNames []string
			if result.GetSchema() != nil {
				for _, field := range result.GetSchema().GetFields() {
					colNames = append(colNames, field.GetName())
				}
			}

			if len(colNames) > 0 {
				fmt.Fprintln(w, strings.Join(colNames, "\t"))
			}

			rows := result.GetFormattedData()
			if len(rows) == 0 {
				rows = result.GetData()
			}

			for _, row := range rows {
				var vals []string
				for _, col := range colNames {
					v, ok := row.GetFields()[col]
					if ok {
						vals = append(vals, fmt.Sprintf("%v", v.AsInterface()))
					} else {
						vals = append(vals, "")
					}
				}
				fmt.Fprintln(w, strings.Join(vals, "\t"))
			}

			w.Flush()
		case *geminidataanalyticspb.DataMessage_BigQueryJob:
			job := d.BigQueryJob
			fmt.Printf("[BigQuery Job] project=%s job=%s location=%s\n", job.GetProjectId(), job.GetJobId(), job.GetLocation())
		case *geminidataanalyticspb.DataMessage_Query:
			query := d.Query
			fmt.Printf("[Data Query] %s\n", query.GetQuestion())
			if name := query.GetName(); name != "" {
				fmt.Printf("  Name: %s\n", name)
			}
		default:
			fmt.Printf("[Data] %v\n", data.Kind)
		}

	case *geminidataanalyticspb.SystemMessage_Error:
		fmt.Fprintf(os.Stderr, "[Error] %s\n", k.Error.GetText())

	case *geminidataanalyticspb.SystemMessage_ExampleQueries:
		for _, q := range k.ExampleQueries.GetExampleQueries() {
			fmt.Printf("[Example] %s\n", q.GetNaturalLanguageQuestion())
		}

	case *geminidataanalyticspb.SystemMessage_Chart:
		chart := k.Chart
		switch ck := chart.Kind.(type) {
		case *geminidataanalyticspb.ChartMessage_Query:
			query := ck.Query
			fmt.Printf("[Chart Query] instructions=%q data_result=%s\n", query.GetInstructions(), query.GetDataResultName())
		case *geminidataanalyticspb.ChartMessage_Result:
			result := ck.Result
			if vc := result.GetVegaConfig(); vc != nil {
				b, err := json.MarshalIndent(vc.AsMap(), "", "  ")
				if err == nil {
					fmt.Printf("[Chart Vega Config]\n%s\n", string(b))
					pngData, err := renderVegaLite(b)
					if err == nil {
						if err := writeKittyImage(os.Stdout, pngData, "image/png"); err != nil {
							fmt.Fprintf(os.Stderr, "chart render error: %v\n", err)
						}
					} else {
						fmt.Fprintf(os.Stderr, "vl2png error: %v\n", err)
					}
				}
			}
			if img := result.GetImage(); img != nil && len(img.GetData()) > 0 {
				fmt.Printf("[Chart Image] %s (%d bytes)\n", img.GetMimeType(), len(img.GetData()))
				if err := writeKittyImage(os.Stdout, img.GetData(), img.GetMimeType()); err != nil {
					fmt.Fprintf(os.Stderr, "chart image error: %v\n", err)
				}
			}
		default:
			fmt.Printf("[Chart] %v\n", chart.Kind)
		}

	case *geminidataanalyticspb.SystemMessage_Schema:
		schema := k.Schema
		switch sk := schema.Kind.(type) {
		case *geminidataanalyticspb.SchemaMessage_Query:
			fmt.Printf("[Schema Query] %s\n", sk.Query.GetQuestion())
		case *geminidataanalyticspb.SchemaMessage_Result:
			for _, ds := range sk.Result.GetDatasources() {
				switch ref := ds.Reference.(type) {
				case *geminidataanalyticspb.Datasource_BigqueryTableReference:
					bq := ref.BigqueryTableReference
					fmt.Printf("[Schema] %s.%s.%s\n", bq.GetProjectId(), bq.GetDatasetId(), bq.GetTableId())
				default:
					fmt.Println("[Schema] (datasource)")
				}
				if s := ds.GetSchema(); s != nil {
					if desc := s.GetDescription(); desc != "" {
						fmt.Printf("  Description: %s\n", desc)
					}
					if len(s.GetFields()) > 0 {
						printFields(s.GetFields(), 1)
					}
				}
			}
		default:
			fmt.Printf("[Schema] %v\n", schema.Kind)
		}

	case *geminidataanalyticspb.SystemMessage_Analysis:
		analysis := k.Analysis
		switch ak := analysis.Kind.(type) {
		case *geminidataanalyticspb.AnalysisMessage_Query:
			query := ak.Query
			fmt.Printf("[Analysis Query] %s\n", query.GetQuestion())
			if names := query.GetDataResultNames(); len(names) > 0 {
				fmt.Printf("  Data results: %s\n", strings.Join(names, ", "))
			}
		case *geminidataanalyticspb.AnalysisMessage_ProgressEvent:
			event := ak.ProgressEvent
			switch ev := event.Kind.(type) {
			case *geminidataanalyticspb.AnalysisEvent_PlannerReasoning:
				fmt.Printf("[Analysis Planner] %s\n", ev.PlannerReasoning)
			case *geminidataanalyticspb.AnalysisEvent_CoderInstruction:
				fmt.Printf("[Analysis Instruction] %s\n", ev.CoderInstruction)
			case *geminidataanalyticspb.AnalysisEvent_Code:
				fmt.Printf("[Analysis Code]\n%s\n", ev.Code)
			case *geminidataanalyticspb.AnalysisEvent_ExecutionOutput:
				fmt.Printf("[Analysis Output] %s\n", ev.ExecutionOutput)
			case *geminidataanalyticspb.AnalysisEvent_ExecutionError:
				fmt.Fprintf(os.Stderr, "[Analysis Exec Error] %s\n", ev.ExecutionError)
			case *geminidataanalyticspb.AnalysisEvent_ResultVegaChartJson:
				var m any
				if err := json.Unmarshal([]byte(ev.ResultVegaChartJson), &m); err == nil {
					b, _ := json.MarshalIndent(m, "", "  ")
					fmt.Printf("[Analysis Chart]\n%s\n", string(b))
				} else {
					fmt.Printf("[Analysis Chart]\n%s\n", ev.ResultVegaChartJson)
				}
			case *geminidataanalyticspb.AnalysisEvent_ResultNaturalLanguage:
				fmt.Printf("[Analysis Result] %s\n", ev.ResultNaturalLanguage)
			case *geminidataanalyticspb.AnalysisEvent_ResultCsvData:
				fmt.Printf("[Analysis CSV]\n%s\n", ev.ResultCsvData)
			case *geminidataanalyticspb.AnalysisEvent_ResultReferenceData:
				fmt.Printf("[Analysis Reference] %s\n", ev.ResultReferenceData)
			case *geminidataanalyticspb.AnalysisEvent_Error:
				fmt.Fprintf(os.Stderr, "[Analysis Error] %s\n", ev.Error)
			default:
				fmt.Printf("[Analysis Event] %v\n", event.Kind)
			}
		default:
			fmt.Printf("[Analysis] %v\n", analysis.Kind)
		}

	case *geminidataanalyticspb.SystemMessage_Clarification:
		questions := k.Clarification.GetQuestions()
		multiQ := len(questions) > 1
		for i, q := range questions {
			prefix := ""
			if multiQ {
				prefix = fmt.Sprintf("Q%d: ", i+1)
			}
			mode := ""
			switch q.GetSelectionMode() {
			case geminidataanalyticspb.ClarificationQuestion_SINGLE_SELECT:
				mode = " (select one)"
			case geminidataanalyticspb.ClarificationQuestion_MULTI_SELECT:
				mode = " (select multiple)"
			}
			fmt.Printf("[Clarification]\n  %s%s%s\n", prefix, q.GetQuestion(), mode)
			for j, opt := range q.GetOptions() {
				fmt.Printf("    %d) %s\n", j+1, opt)
			}
		}

	default:
		fmt.Printf("[Unknown] %v\n", sysMsg.Kind)
	}
}

func writeKittyImage(w io.Writer, data []byte, mimeType string) error {
	var pngBuf bytes.Buffer
	if mimeType == "image/png" {
		pngBuf.Write(data)
	} else {
		img, _, err := image.Decode(bytes.NewReader(data))
		if err != nil {
			return err
		}
		if err := png.Encode(&pngBuf, img); err != nil {
			return err
		}
	}

	encoded := base64.StdEncoding.EncodeToString(pngBuf.Bytes())

	const chunkSize = 4096
	chunks := make([]string, 0, (len(encoded)+chunkSize-1)/chunkSize)
	for len(encoded) > chunkSize {
		chunks = append(chunks, encoded[:chunkSize])
		encoded = encoded[chunkSize:]
	}
	chunks = append(chunks, encoded)

	if len(chunks) == 1 {
		fmt.Fprintf(w, "\033_Ga=T,f=100,m=0;%s\033\\", chunks[0])
	} else {
		for i, chunk := range chunks {
			switch {
			case i == 0:
				fmt.Fprintf(w, "\033_Ga=T,f=100,m=1;%s\033\\", chunk)
			case i == len(chunks)-1:
				fmt.Fprintf(w, "\033_Gm=0;%s\033\\", chunk)
			default:
				fmt.Fprintf(w, "\033_Gm=1;%s\033\\", chunk)
			}
		}
	}

	fmt.Fprintln(w)
	return nil
}

func printFields(fields []*geminidataanalyticspb.Field, depth int) {
	indent := strings.Repeat("  ", depth)

	w := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
	fmt.Fprintf(w, "%sNAME\tTYPE\tMODE\tDESCRIPTION\n", indent)
	fmt.Fprintf(w, "%s----\t----\t----\t-----------\n", indent)

	for _, f := range fields {
		fmt.Fprintf(w, "%s%s\t%s\t%s\t%s\n", indent, f.GetName(), f.GetType(), f.GetMode(), f.GetDescription())
	}
	w.Flush()

	for _, f := range fields {
		if len(f.GetSubfields()) > 0 {
			fmt.Printf("%s%s (subfields):\n", indent, f.GetName())
			printFields(f.GetSubfields(), depth+1)
		}
	}
}

func renderVegaLite(specJSON []byte) ([]byte, error) {
	if _, err := exec.LookPath("vl-convert"); err != nil {
		return nil, fmt.Errorf("vl-convert command not found; install with: cargo install vl-convert --locked")
	}

	var spec map[string]any
	if err := json.Unmarshal(specJSON, &spec); err != nil {
		return nil, err
	}
	if _, ok := spec["$schema"]; !ok {
		spec["$schema"] = "https://vega.github.io/schema/vega-lite/v5.json"
	}
	enriched, err := json.Marshal(spec)
	if err != nil {
		return nil, err
	}

	cmd := exec.Command("vl-convert", "vl2png", "-i", "/dev/stdin", "-o", "/dev/stdout")
	cmd.Stdin = bytes.NewReader(enriched)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("%w: %s", err, stderr.String())
	}
	return out, nil
}
