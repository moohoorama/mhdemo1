// node export.js > record.json : runs the plan sketch's simulation (sim.js) and prints what xiangyang_gate.py turns
// into scene steps — every person's place and facing ten times a second, the blows, the falls, the arrows, the bubbles.
const fs = require('fs'), path = require('path');
let src = fs.readFileSync(path.join(__dirname, 'sim.js'), 'utf8');
const must = (a, b) => { if (!src.includes(a)) throw new Error('sim.js changed: ' + a); src = src.replace(a, b); };
must('function blow(a,b,t){', 'function blow(a,b,t){const hp=b.hp,al=b.alive,w=!!b.wounded;blow0(a,b,t);LOG.blows.push({t,a:a.id,b:b.id,kill:al&&!b.alive,wound:!w&&!!b.wounded,hit:b.hp<hp})}\nfunction blow0(a,b,t){');
must('function fell(b,t){', 'function fell(b,t){fell0(b,t);LOG.falls.push({t,id:b.id,wound:!!b.wounded&&b.alive})}\nfunction fell0(b,t){');
must('const a={x0:e.x,y0:e.y,x:ax,y:ay,t0:t,t1:t+fl,stick:true};', 'const a={from:e.id,to:c.id,x0:e.x,y0:e.y,x:ax,y:ay,t0:t,t1:t+fl,stick:true};');
must('const ar={x0:a.x,y0:a.y-4,', 'const ar={from:a.id,to:tg.id,x0:a.x,y0:a.y-4,');
const dummy = new Proxy(function () {}, { get: (t, k) => k === 'width' ? 10 : dummy, apply: () => dummy, set: () => true });
const stub = 'const LOG={blows:[],falls:[]};const document={getElementById:()=>dummy,querySelectorAll:()=>[],createElement:()=>dummy};const location={hash:"#t=1"};const performance={now:()=>0};const requestAnimationFrame=()=>{};';
const tail = `
const tag=new Map();const mark=(l,n)=>l.forEach((e,i)=>tag.set(e,[n,i]));
mark(archers,'archer');mark(sally,'sally');mark(front,'front');mark(second,'second');mark(rear,'rear');mark(bows,'bow');mark(folk,'folk');
mark(waveA,'waveA');mark(waveA2,'waveA2');mark(late,'late');mark(bandB,'bandB');mark(bandC,'bandC');mark(bandD,'bandD');
[[liubei,'liubei'],[zhangfei,'zhangfei'],[zhaoyun,'zhaoyun'],[jianyong,'jianyong'],[caimao,'caimao'],[caizhong,'caizhong'],[kuai,'kuai'],[balk2,'balk2']].forEach(([e,n])=>tag.set(e,[n,0]));
const EVERY=3,r1=x=>Math.round(x*10)/10;
const out={D,SEND,dt:DT*EVERY,wall:WALL,gate:GATE,moat:MOAT,
 ents:ents.map(e=>({id:e.id,group:tag.get(e)[0],n:tag.get(e)[1],side:e.side,ride:e.ride,start:e.start||0,die:e.die>1e8?null:e.die,wound:e.wT==null?null:e.wT,south:!!e.south,knot:!!e.knot})),
 x:[],y:[],f:[],brace:[],blows:LOG.blows,falls:LOG.falls,
 arrows:arrows.map(a=>({t0:a.t0,t1:a.t1,from:a.from,to:a.to,x:r1(a.x),y:r1(a.y),stick:a.stick})),
 bubbles:bubbles.map(b=>({id:b.e.id,t:b.t0,dur:b.t1-b.t0,text:b.text})),bigs,boxes};
for(let f=0;f<NF;f+=EVERY){const o=f*N;out.x.push(Array.from(RX.subarray(o,o+N),r1));out.y.push(Array.from(RY.subarray(o,o+N),r1));out.f.push(Array.from(RF.subarray(o,o+N),x=>Math.round(x*100)/100));out.brace.push(Array.from(RB.subarray(o,o+N)))}
process.stdout.write(JSON.stringify(out));
`;
new Function('dummy', stub + src + tail)(dummy);
