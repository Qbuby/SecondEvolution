package signal

import (
	"fmt"
	"math"
	"strings"
)

// Rates are the breathing frequencies (Hz) of the three scenes.
var Rates = [3]float64{0.22, 0.13, 0.27}

// Scenes names the three selectable breathing rhythms, in mode order.
var Scenes = [3]string{"rest", "slow", "quick"}

// Duration is the length of the loop in seconds.
const Duration = 30

// RowsPerScene is the number of samples per scene (20 ms step).
const RowsPerScene = 1500

// Sample returns the relative amplitudes of chest, abdomen and silk at time t.
func Sample(mode int, t float64) [3]float64 {
	f := Rates[mode]
	wave := func(freq, delay float64) float64 {
		return math.Sin(2 * math.Pi * freq * (t - delay))
	}
	return [3]float64{
		0.75 * wave(f, 0),
		0.58*wave(f, 0.36) + 0.065*wave(2*f, 0),
		0.42*wave(f, 0.8) + 0.04*wave(3*f, 0),
	}
}

// CSV renders every scene as comma-separated rows with a header line.
func CSV() string {
	var b strings.Builder
	b.WriteString("scene,time_s,chest,abdomen,fabric")
	for m, name := range Scenes {
		for i := 0; i < RowsPerScene; i++ {
			t := float64(i) / 50
			v := Sample(m, t)
			fmt.Fprintf(&b, "\n%s,%.2f,%.5f,%.5f,%.5f", name, t, v[0], v[1], v[2])
		}
	}
	return b.String()
}

// SceneCSV renders a single scene, with the same header.
func SceneCSV(mode int) string {
	lines := strings.Split(CSV(), "\n")
	start := 1 + mode*RowsPerScene
	return strings.Join(append(lines[:1:1], lines[start:start+RowsPerScene]...), "\n")
}

/* ------------------------------------------------------------------ */
/* SE BCI-16: 16-channel synthetic EEG generator                        */
/* ------------------------------------------------------------------ */

// SE16Labels names the sixteen electrodes, in channel order.
var SE16Labels = [16]string{"Fp1", "Fp2", "F7", "F3", "F4", "F8", "T7", "C3", "C4", "T8", "P7", "P3", "P4", "P8", "O1", "O2"}

// SE16Rate is the simulated sampling rate in Hz.
const SE16Rate = 250

// SE16Sample returns one electrode's relative amplitude at time t.
func SE16Sample(i int, t, hz float64) float64 {
	wave := func(f, p float64) float64 { return math.Sin(2*math.Pi*f*t + p) }
	p := float64(i%2)*0.85 + float64(i)*0.46
	ii := float64(i)
	return (0.38+0.12*wave(0.35+ii*0.04, p)+0.01*ii)*wave(hz, p) +
		0.14*wave(3.7+ii*0.18, p*2) +
		0.09*wave(18.6+ii*0.25, p*0.65) +
		0.05*wave(35.6-ii*0.31, p)
}

// SE16CSV renders ten seconds across all sixteen channels.
func SE16CSV(hz float64) string {
	var b strings.Builder
	b.WriteString("time_s,synthetic_hz")
	for _, l := range SE16Labels {
		b.WriteString("," + l)
	}
	for j := 0; j < SE16Rate*10; j++ {
		t := float64(j) / float64(SE16Rate)
		fmt.Fprintf(&b, "\n%.3f,%g", t, hz)
		for i := range SE16Labels {
			fmt.Fprintf(&b, ",%.5f", SE16Sample(i, t, hz))
		}
	}
	return b.String()
}

// SE16Source is the browser/Node script offered for download, so the
// downloaded generator matches what this server produces byte for byte.
const SE16Source = `/* SecondEvolution | SE BCI-16 | Synthetic EEG sample generator
   Illustrative data only. No device input. Values use relative units.
   Example: node SE-BCI-16-demo.js > demo.csv
   Browser: load as a script, then call SE16Sim.csv(10).
*/
const SE16Sim = (() => {
 const labels = ['Fp1','Fp2','F7','F3','F4','F8','T7','C3','C4','T8','P7','P3','P4','P8','O1','O2'];
 const rate = 250;
 function sample(i, t, hz = 10) {
   const wave = (f,p) => Math.sin(2*Math.PI*f*t+p);
   const p = (i%2 ? .85 : 0) + i*.46;
   return (.38+.12*wave(.35+i*.04,p)+.01*i)*wave(hz,p)
    +.14*wave(3.7+i*.18,p*2)+.09*wave(18.6+i*.25,p*.65)+.05*wave(35.6-i*.31,p);
 }
 function csv(hz=10) {
   const rows = [['time_s','synthetic_hz',...labels].join(',')];
   for(let j=0;j<rate*10;j++){
     const t=j/rate;
     rows.push([t.toFixed(3),hz,...labels.map((_,i)=>sample(i,t,hz).toFixed(5))].join(','));
   }
   return rows.join('\n');
 }
 return {labels,rate,sample,csv};
})();
if(typeof module!=='undefined' && module.exports){
 module.exports=SE16Sim;
 if(typeof require==='function' && require.main===module)console.log(SE16Sim.csv());
}
`
