// The script of the approved plan sketch (result/20261203/ch26-rework/s2-plan/index.html, 5th cut), copied as it is:
// a 30-steps-a-second simulation of the scene recorded once at load. export.js runs it without a browser.
const cv=document.getElementById('c'),cx=cv.getContext('2d');
const W=960,H=640,D=6.2,SEND=61.0,END=SEND+D,DT=1/30,NF=Math.round(END/DT)+2;
// Times in the script below are scene times; the page clock runs D seconds ahead (the opening talk was lengthened by D).
let seed=26;const rnd=()=>((seed=(seed*16807)%2147483647)/2147483647);
const rr=(a,b)=>a+rnd()*(b-a);
const C={shu:'#3f9e45',folk:'#e3d4ad',jing:'#2aa1a1',wei:'#2c3f8f'};
const SOUTH=Math.PI/2,NORTH=-Math.PI/2,WEST=Math.PI,EAST=0;
// Everything is simulated once at load (30 steps a second) and recorded; drawing only reads the record. Each person has a
// `think` that sets where he wants to be and whom he strikes; bodies push each other apart, so nobody walks through anybody.
const ents=[];
function ent(side,x,y,o={}){const e={id:ents.length,side,x,y,vx:0,vy:0,kx:0,ky:0,r:o.r||(side==='folk'?5:6),name:o.name||'',ride:!!o.ride,
 face:side==='jing'?NORTH:SOUTH,lock:side==='jing'?NORTH:SOUTH,faceT:null,keys:[[0,x,y]],spd:o.spd||(o.ride?130:62),hp:o.hp||3,
 alive:true,die:1e9,foe:null,natt:0,cd:0,scan:0,think:postThink,ph:rnd()*6.28,gx:x,gy:y,vmax:0,fid:o.fid==null?1.6:o.fid,brace:false,
 start:o.start||0,lunges:[],idleT:0,wheel:0,mass:o.ride?3:(side==='folk'?.6:1)};ents.push(e);return e}
function at(e,t){const k=e.keys;if(t<=k[0][0])return[k[0][1],k[0][2]];for(let i=1;i<k.length;i++){if(t<=k[i][0]){const a=k[i-1],b=k[i];let u=(t-a[0])/Math.max(1e-6,b[0]-a[0]);u=u<.5?2*u*u:1-Math.pow(-2*u+2,2)/2;return[a[1]+(b[1]-a[1])*u,a[2]+(b[2]-a[2])*u]}}const l=k[k.length-1];return[l[1],l[2]]}
function go(e,t0,t1,x,y){const p=at(e,t0);e.keys.push([t0,p[0],p[1]],[t1,x,y])}
function goRel(e,t0,t1,dx,dy){const p=at(e,t0);go(e,t0,t1,p[0]+dx,p[1]+dy)}
const arrows=[],shields=[],sparks=[],bubbles=[],boxes=[],bigs=[],cams=[],todo=[],landing=[];
function on(t,fn){todo.push([t,fn])}
function bubble(e,t0,text,dur=2.2,prop=false){bubbles.push({e,t0,t1:t0+dur,text,prop})}
function box(t0,t1,who,text,prop=false){boxes.push({t0,t1,who,text,prop})}
function cam(t,x,y){cams.push([t,x,y])}
const dist=(a,b)=>Math.hypot(a.x-b.x,a.y-b.y);
// ---- the stage -------------------------------------------------------------------------------------------------
const WALL=700,GATE=600,MOAT=657;
const archers=[];for(let x=462;x<=750;x+=24){if(Math.abs(x-GATE)<34)continue;archers.push(ent('jing',x,WALL+6,{fid:1}))}
const caimao=ent('jing',646,WALL+15,{name:'채모',r:9}),caizhong=ent('jing',553,WALL+16,{name:'채중',r:8}),kuai=ent('jing',690,WALL+28,{name:'괴월',r:8});
const balk1=archers.find(a=>a.x>650),balk2=ent('jing',664,WALL+30);
// 형주 foot wait out of sight deep inside the castle and march up the gate road when 채모 gives the order
const sally=[];for(let i=0;i<22;i++){const s=ent('jing',579+(i%4)*14,940+Math.floor(i/4)*17,{fid:1});s.sally=true;s.hp=2;sally.push(s)}
// 유비's host before the moat, facing the gate
const front=[],second=[],rear=[];
for(let x=470;x<=730;x+=20)front.push(ent('shu',x,622));
for(let x=480;x<=720;x+=20)second.push(ent('shu',x,602));
for(let x=500;x<=700;x+=20)rear.push(ent('shu',x,518));
const liubei=ent('shu',600,570,{name:'유비',ride:0,r:9,spd:66}),zhangfei=ent('shu',645,572,{name:'장비',ride:1,r:10,spd:150}),zhaoyun=ent('shu',555,572,{name:'조운',ride:1,r:10,spd:150}),jianyong=ent('shu',600,541,{name:'간옹',r:8});
liubei.plot=jianyong.plot=true;zhangfei.hero=zhaoyun.hero=true;zhangfei.killP=zhaoyun.killP=1;
const bows=[ent('shu',548,543),ent('shu',574,543),ent('shu',626,543),ent('shu',652,543)];
const foot=[...front,...second,...rear];
const host=[...foot,...bows];
const folk=[];for(let i=0;i<44;i++)folk.push(ent('folk',430+rnd()*340,410+rnd()*78,{spd:78}));
// 조조's riders wait off the north-west edge: the first wave (the two at the head, the two who take 장비·조운 on, the flank and the
// south corner), the second wave on the north face, stragglers, and the band that goes for the folk
const rider=(x,y,start,spd)=>{const r=ent('wei',x,y,{ride:1,r:8,start,spd:spd||150});r.think=seekThink;r.lock=null;r.face=.4;r.cruel=rnd()<.7;return r};
const waveA=[];for(let i=0;i<15;i++)waveA.push(rider(-50-(i%5)*34-rnd()*12,170+Math.floor(i/5)*36+rnd()*12,15.8+i*.06,172));
const waveA2=[];for(let i=0;i<7;i++)waveA2.push(rider(-60-(i%4)*36-rnd()*12,40+Math.floor(i/4)*36+rnd()*10,17.3+i*.12,140));
const late=[22.4,24.6,26.4,28.2].map((t,i)=>rider(-70-i*8,120+i*30,t,140));
const bandB=[];for(let i=0;i<8;i++)bandB.push(rider(-60-(i%4)*36,90+Math.floor(i/4)*38+rnd()*8,32.5+i*.1,142));
const bandC=[];for(let i=0;i<9;i++)bandC.push(rider(-60-(i%5)*34-rnd()*10,150+Math.floor(i/5)*38+rnd()*10,39.0+i*.07,162));
const bandD=[];for(let i=0;i<7;i++)bandD.push(rider(120-(i%4)*32-rnd()*10,180+Math.floor(i/4)*42+rnd()*12,46.5+i*.12,168));
const riders=[...waveA,...waveA2,...late,...bandB,...bandC,...bandD];
// ---- what people do ------------------------------------------------------------------------------------------------
function shuf(e,t){const k=Math.floor(t/1.3+e.ph);let h=Math.sin(k*12.9898+e.id*78.233)*43758.5453;h=(h-Math.floor(h))*6.283;return[Math.cos(h)*e.fid,Math.sin(h)*e.fid*.7]}
function postThink(e,t){const p=at(e,t),s=shuf(e,t);e.gx=p[0]+s[0];e.gy=p[1]+s[1];e.vmax=95;e.faceT=e.lock;e.brace=!!(e.braces&&e.braces.some(b=>t>=b[0]&&t<b[1]))}
const reach=(a,b)=>a.r+b.r+5;
const P={'shu>wei':.14,'wei>shu':.13,'shu>jing':.2,'jing>shu':.17};
let woundN=0,routN=0,folkN=0,arrowKills=0;
function fell(b,t){
 if(b.side==='shu'&&!b.run&&b.role&&!b.doomed&&t<46.5&&woundN<6&&rnd()<.4){woundN++;b.wounded=true;b.foe=null;b.think=woundThink;b.spd=13;b.brace=false;b.wT=t;callHelp(b,t)}
 else{b.alive=false;b.die=t;b.foe=null}
 if(b.role&&b.role!=='ring'&&b.home&&!b.doomed){const r=nearestRing(b.home);if(r){r.role=b.role;r.post={x:b.home.x,y:b.home.y};r.home=b.home;r.leash=30;r.eng=55;r.out=b.out;r.roam=false;r.spd=75;reRing()}}}
function blow(a,b,t){
 a.cd=t+rr(.55,1);a.act=b.act=t;
 const d=dist(a,b)||1,ux=(b.x-a.x)/d,uy=(b.y-a.y)/d;a.lunges.push([t,ux,uy]);
 let hit=false,kill=false;
 if(b.side==='folk')kill=true;
 else if(b.plot||b.hero){}
 else if(a.hero){if(b.hp<50&&rnd()<a.killP)kill=true}
 else if(b.doomed){if(rnd()<.6)kill=true}
 else if(b.run){if(routN<7&&rnd()<.32){kill=true;routN++}}
 else if(rnd()<(P[a.side+'>'+b.side]||0)*(a.side==='wei'&&t>PUSH0&&t<48?1.25:.9)*(b.goT?.3:1)){hit=true;b.hp--;if(b.hp<=0)kill=true}
 sparks.push({t,x:a.x+ux*(a.r+2),y:a.y+uy*(a.r+2),k:hit||kill?1:0});
 if(kill){fell(b,t);return}
 b.kx+=ux*(hit?46:18);b.ky+=uy*(hit?46:18);
 if(!hit)shields.push({e:b,t0:t,t1:t+.3});
 if(hit&&b.post&&b.role!=='ring'){b.post.x+=ux*4;b.post.y+=uy*4}
 if(!b.foe&&b.fights)b.foe=a;
 if(a.ride&&!a.hero&&!a.duel&&b.side!=='folk'&&rnd()<.3)a.wheel=t+.8;}
// close to striking distance of the foe (riders now and then wheel off and come in again) and strike when within reach
function engage(e,f,t){
 let dx=e.x-f.x,dy=e.y-f.y;const d=Math.hypot(dx,dy)||1;dx/=d;dy/=d;
 if(e.circ){const c=Math.cos(.5*e.circ),s=Math.sin(.5*e.circ);[dx,dy]=[dx*c-dy*s,dx*s+dy*c]}
 const so=e.r+f.r+2+(e.wheel>t?22:0);
 e.gx=f.x+dx*so;e.gy=f.y+dy*so;
 if(e.leash!=null&&e.post){const lx=e.gx-e.post.x,ly=e.gy-e.post.y,l=Math.hypot(lx,ly);if(l>e.leash){e.gx=e.post.x+lx/l*e.leash;e.gy=e.post.y+ly/l*e.leash}}
 e.vmax=d>so+26?e.spd:Math.max(46,e.spd*.5);e.faceT=Math.atan2(f.y-e.y,f.x-e.x);e.brace=false;
 if(d<=reach(e,f)&&t>=e.cd&&!(e.wheel>t))blow(e,f,t)}
let hostile=[],prey=[],friends=[],weiLive=[],folkLive=[];
// the press: from PUSH0 the whole host gives ground eastward, each man at his own pace, into the folk behind it
const PUSH0=37.5,PUSH1=44.5,PUSHD=205;
function pushAt(t){let u=Math.max(0,Math.min(1,(t-PUSH0)/(PUSH1-PUSH0)));u=u*u*(3-2*u);return u*PUSHD}
function pick(e,cands,maxAtt,range,px,py,pr){let best=null,bs=1e9;for(const c of cands){const d=dist(e,c);if(d>range)continue;if(pr!=null&&Math.hypot(c.x-px,c.y-py)>pr)continue;const n=c.natt-(e.foe===c?1:0);if(n>=(c.hero?Math.max(maxAtt,3):maxAtt))continue;const s=d+n*45;if(s<bs){bs=s;best=c}}return best}
function nearest(e,list,range){let best=null,bd=range;for(const c of list){const d=dist(e,c);if(d<bd){bd=d;best=c}}return best}
// 유비군 foot: hold a post on one face of the square, step out to meet whoever comes at it, help a neighbour, run to the
// nearest fight when nothing comes
function guardThink(e,t){
 if(e.role==='ring'){if(!e.foe)e.ra+=.2*DT;e.post={x:liubei.x+Math.cos(e.ra)*31,y:liubei.y+Math.sin(e.ra)*31};e.out=e.ra}
 if(e.nextT&&t>=e.nextT){e.post=e.home=e.nextPost;e.nextT=0}
 if(e.foe&&(!e.foe.alive||Math.hypot(e.foe.x-e.post.x,e.foe.y-e.post.y)>e.leash+36))e.foe=null;
 if(!e.foe&&t>=e.scan){e.scan=t+.25;e.foe=pick(e,hostile,2,e.eng,e.post.x,e.post.y,e.leash+28)}
 if(e.foe){e.idleT=t;engage(e,e.foe,t);return}
 const s=shuf(e,t);e.gx=e.post.x+s[0];e.gy=e.post.y+s[1];e.vmax=e.spd;e.brace=true;
 const n=nearest(e,hostile,230);e.faceT=n?Math.atan2(n.y-e.y,n.x-e.x):e.out;
 if(e.roam&&t-e.idleT>e.wait){const c=pick(e,hostile,2,440);if(c){const hx=liubei.x-c.x,hy=liubei.y-c.y,h=Math.hypot(hx,hy)||1;e.post={x:c.x+hx/h*20,y:c.y+hy/h*20};e.idleT=t}}}
// a man struck down but alive drags himself to 유비's side; a man from the ring runs out and brings him in
function woundThink(e,t){const tx=liubei.x+Math.cos(e.ph)*15,ty=liubei.y+Math.sin(e.ph)*15+2;e.gx=tx;e.gy=ty;e.vmax=e.spd;e.faceT=null;e.brace=false;
 if(Math.hypot(tx-e.x,ty-e.y)<6&&e.helper){const h=e.helper;e.helper=null;h.role='ring';h.think=guardThink;reRing()}}
function dragThink(e,t){const w=e.drag;if(!w||!w.alive||w.run||e.role!=='drag'){e.think=guardThink;if(e.role==='drag'){e.role='ring';reRing()}return}
 const d=dist(e,w);if(d<w.r+e.r+3)w.spd=27;const ux=(w.x-liubei.x),uy=(w.y-liubei.y),u=Math.hypot(ux,uy)||1;
 e.gx=w.x+ux/u*(w.r+e.r);e.gy=w.y+uy/u*(w.r+e.r);e.vmax=d>20?80:30;e.faceT=Math.atan2(uy,ux);e.brace=d<20}
const ringMen=()=>foot.filter(e=>e.alive&&!e.wounded&&e.role==='ring');
function nearestRing(p){const m=ringMen();if(m.length<=3)return null;let b=null,bd=1e9;for(const e of m){const d=Math.hypot(e.x-p.x,e.y-p.y);if(d<bd){bd=d;b=e}}return b}
function callHelp(w,t){const h=nearestRing(w);if(!h)return;h.role='drag';h.drag=w;h.think=dragThink;h.foe=null;w.helper=h;reRing()}
function reRing(){const m=ringMen().sort((a,b)=>Math.atan2(a.y-liubei.y,a.x-liubei.x)-Math.atan2(b.y-liubei.y,b.x-liubei.x));const base=m.length?Math.atan2(m[0].y-liubei.y,m[0].x-liubei.x):0;m.forEach((e,i)=>e.ra=base+i/m.length*6.283)}
// 간옹 and the bowmen: shoot the nearest rider still coming who is clear of our own people, along a lane with none of our
// people in it; draw the sword when a foe is on them
function bowThink(e,t){
 const n=e.plot?null:nearest(e,hostile,34);
 if(n){e.foe=n;engage(e,n,t);return}
 e.foe=null;const s=shuf(e,t);e.gx=e.post.x+s[0];e.gy=e.post.y+s[1];e.vmax=e.spd;e.brace=false;
 if(t>=e.cd2){let best=null,bd=300;
  for(const c of hostile){const d=dist(e,c);if(d<50||d>=bd)continue;
   const fl=d/400,ax=c.x+c.vx*fl,ay=c.y+c.vy*fl;let ok=true;
   for(const f of friends){if(f===e)continue;if(Math.hypot(f.x-ax,f.y-ay)<34||Math.hypot(f.x-c.x,f.y-c.y)<30){ok=false;break}
    const sx=ax-e.x,sy=ay-e.y,u=Math.max(0,Math.min(1,((f.x-e.x)*sx+(f.y-e.y)*sy)/(sx*sx+sy*sy)));if(Math.hypot(e.x+sx*u-f.x,e.y+sy*u-f.y)<f.r+4){ok=false;break}}
   if(ok){best=[c,ax,ay,fl];bd=d}}
  if(best){const[c,ax,ay,fl]=best;e.cd2=t+rr(1,1.5);e.shotT=t;e.aim=Math.atan2(ay-e.y,ax-e.x);e.aimT=t+.5;e.lunges.push([t,-Math.cos(e.aim)*.4,-Math.sin(e.aim)*.4]);
   const a={x0:e.x,y0:e.y,x:ax,y:ay,t0:t,t1:t+fl,stick:true};arrows.push(a);landing.push({t:t+fl,a,c})}
  else{e.cd2=t+.15;if(t-e.shotT>2.4){e.shotT=t;e.post={x:e.anc.x+rr(-45,45),y:e.anc.y+rr(-9,9)}}}}
 e.faceT=t<e.aimT?e.aim:e.out}
// 조조 riders and 형주 foot: ride the way in, then go for the nearest man not already taken, fight whoever bars the way,
// and keep after them when they run
function follow(e,t){const p=e.path[0];e.gx=p[0];e.gy=p[1];e.vmax=e.spd;e.faceT=null;if(p[2]?e.y<=p[1]+3:Math.hypot(p[0]-e.x,p[1]-e.y)<18)e.path.shift();
 if(e.near&&e.path.length){const c=pick(e,prey,1,e.near)||(!e.duel&&e.path.length<2&&pick(e,prey,2,e.near));if(c){e.path=[];e.foe=c}}
 return e.path.length>0}
function seekThink(e,t){
 if(t<e.start){e.gx=e.x;e.gy=e.y;e.vmax=0;return}
 if(e.path&&e.path.length&&follow(e,t))return;
 if(e.foe&&(!e.foe.alive||e.foe.wounded))e.foe=null;
 // once the line has been pushed into the folk a rider strikes whoever is within reach, soldier or not
 if(e.ride&&!e.duel&&t>38.5&&t<58.5&&folkN<12){const f=nearest(e,folkLive,130);if(f){const inC=e.foe&&dist(e,e.foe)<=reach(e,e.foe)+4;
  if(dist(e,f)<=reach(e,f)){if(t>=e.cd){folkN++;blow(e,f,t)}}
  else if(e.cruel&&!inC){e.foe=null;e.gx=f.x;e.gy=f.y;e.vmax=115;e.faceT=Math.atan2(f.y-e.y,f.x-e.x);return}}}
 if(e.duel){if(e.duel.alive)e.foe=e.duel}
 else{const inC=e.foe&&dist(e,e.foe)<=reach(e,e.foe)+4;
  if(!e.foe||(!inC&&t>=e.scan)){e.scan=t+.7;e.foe=pick(e,prey,e.ride?1:2,1e5)||pick(e,prey,2,1e5)||pick(e,prey,4,1e5)}
  if(e.foe&&!inC){const gx=e.foe.x-e.x,gy=e.foe.y-e.y,g=Math.hypot(gx,gy)||1;for(const c of prey){if(c===e.foe)continue;const d=dist(e,c);if(d<e.r+c.r+4&&((c.x-e.x)*gx+(c.y-e.y)*gy)/(g*d)>.3){e.foe=c;break}}}}
 if(e.foe){engage(e,e.foe,t);if(e.spd>115)e.spd=115}
 else{const s=shuf(e,t);e.gx=e.x+s[0]*8;e.gy=e.y+s[1]*8;e.vmax=40;e.faceT=null}}
// 장비 and 조운
function heroThink(e,t){
 if(e.mode==='hunt'){if(e.foe&&!e.foe.alive)e.foe=e.next.shift()||null;if(e.foe){engage(e,e.foe,t);if(t>PUSH0&&e.x<liubei.x-165){e.gx=Math.max(e.gx,e.x+22);e.vmax=Math.max(e.vmax,62)}return}e.mode='cover';e.killP=.18}
 if(e.mode==='cover'){const px=liubei.x+e.off[0],py=liubei.y+e.off[1];e.post={x:px,y:py};
  if(e.foe&&(!e.foe.alive||Math.hypot(e.foe.x-px,e.foe.y-py)>e.eng+30))e.foe=null;
  if(!e.foe)e.foe=pick(e,hostile,9,1e5,px,py,e.eng);
  if(e.foe){engage(e,e.foe,t);return}
  e.gx=px;e.gy=py;e.vmax=e.spd;const n=nearest(e,hostile,260);e.faceT=n?Math.atan2(n.y-e.y,n.x-e.x):e.out;return}
 postThink(e,t)}
// the break-out: soldiers escort 유비 and the folk east, gradually scattering and fighting pursuing foes all the way
function runThink(e,t){
 const el=Math.max(0,t-47.8),sc=Math.min(1,el/9);
 const sx=liubei.x+e.off[0]+(e.sdx||0)*sc,sy=liubei.y+e.off[1]+(e.sdy||0)*sc;e.brace=false;
 if(t<e.goT){if(e.foe&&e.foe.alive&&dist(e,e.foe)<reach(e,e.foe)+10){const f=e.foe,d=dist(e,f)||1;e.gx=e.x+(e.x-f.x)/d*10+(sx-e.x)*.2;e.gy=e.y+(e.y-f.y)/d*10+(sy-e.y)*.2;e.vmax=34;e.faceT=Math.atan2(f.y-e.y,f.x-e.x);e.brace=true;if(t>=e.cd)blow(e,f,t)}
  else{e.gx=sx;e.gy=sy;e.vmax=48;e.faceT=null}return}
 e.run=true;e.foe=null;const d=Math.hypot(sx-e.x,sy-e.y);e.gx=sx;e.gy=sy;e.vmax=d>10?(e.wounded?64:84):54;e.faceT=null;
 if(e.wounded)return;
 const n=nearest(e,hostile,e.r+28);
 if(n){const dn=dist(e,n);e.faceT=Math.atan2(n.y-e.y,n.x-e.x);e.brace=true;
  if(dn<=reach(e,n)+2){if(t>=e.cd)blow(e,n,t)}
  else if(dn<e.r+24&&d<70){e.gx=n.x+(e.x-n.x)/dn*(e.r+n.r+2);e.gy=n.y+(e.y-n.y)/dn*(e.r+n.r+2);e.vmax=72}}}
function liubeiThink(e,t){
 if(t<47.8)return postThink(e,t);
 const el=t-47.8;
 e.gx=e.bx+44*el+26;e.gy=e.by-1.5*el+Math.sin(el*.9)*10;e.vmax=48;e.faceT=null;
 const n=nearest(e,hostile,e.r+30);
 if(n){const dn=dist(e,n);e.faceT=Math.atan2(n.y-e.y,n.x-e.x);
  if(dn<=reach(e,n)+4){if(t>=e.cd)blow(e,n,t)}
  else if(dn<e.r+26){e.gx=e.x+(n.x-e.x)/dn*14+14;e.gy=e.y+(n.y-e.y)/dn*14;e.vmax=56}}}
// the folk: run from the riders; some gather east of the host, some run south and turn back at the 형주 foot; scatter during retreat
function folkThink(e,t){
 if(e.joinT&&t>=e.joinT){const u=Math.min(1,(t-e.joinT)/5),sc=Math.max(0,(t-50)/10);if(e.jx==null){e.jx=e.x-liubei.x;e.jy=e.y-liubei.y}
  e.gx=liubei.x+e.jx+(e.tx-e.jx)*u+20+(e.fdx||0)*sc;e.gy=liubei.y+e.jy+(e.ty-e.jy)*u+(e.fdy||0)*sc;e.vmax=u<1&&e.jx>e.tx?40:72;e.faceT=null;return}
 if(!e.panic){postThink(e,t);if(t>(e.south?41.5:44.0)||nearest(e,weiLive,e.south?150:(e.spd<50?45:70))){e.panic=t+rr(0,.35);e.lock=null}return}
 if(t<e.panic){postThink(e,t);return}
 e.faceT=null;
 if(e.south){if(!e.back&&(e.y>e.sy-6||nearest(e,sally.filter(s=>s.alive&&s.out),52))){e.back=t;e.knot=true;if(e===southMan)bubble(e,t,'이쪽은 막혔어!')}
  if(!e.back){e.gx=e.sx;e.gy=e.sy;e.vmax=e.spd;return}}
 if(e.knot){if(e.kx0==null){e.kx0=Math.max(800,e.x+rr(10,40));e.ky0=Math.min(480,e.y+rr(-12,8))}const s=shuf(e,t);e.gx=e.kx0+s[0]*2;e.gy=e.ky0+s[1]*2;e.vmax=e.spd;return}
 const r=nearest(e,weiLive,500);let dx=Math.cos(e.bias),dy=Math.sin(e.bias);
 if(r){const d=dist(e,r)||1,w=Math.max(0,1.6-d/150);dx+=(e.x-r.x)/d*w;dy+=(e.y-r.y)/d*w}
 const d=Math.hypot(dx,dy)||1;e.gx=e.x+dx/d*60;e.gy=Math.max(-200,e.y+dy/d*60);e.vmax=e.spd}
// ---- the timeline ----------------------------------------------------------------------------------------------
cam(-D,120,250);
box(-D,-1.4,'유비','나 유비 현덕이오. 우리는 다른 곳으로 가겠소. 하지만 여기 형주의 백성들이 왔으니, 백성만이라도 성에 들여보내 주시오.');
box(-1.4,1.4,'채모','백성을 앞세워 성문을 열게 하려는 수작인 줄 모를 줄 아느냐!',true);
box(1.4,3.4,'유비','아니오! 나는 성에 들지 않겠소. 백성만이오!',true);
box(3.4,5,'채모','쏴라!');
// the volley: every archer shoots the 유비군 man nearest to him, so the arrows fly side by side straight across the moat
function volley(a,t){let tg=null,bd=1e9;for(const f of front){const d=dist(a,f);if(d<bd){bd=d;tg=f}}const short=rnd()<.28;
 const ar={x0:a.x,y0:a.y-4,x:tg.x+rr(-3,3)+(tg.x-a.x)*(short?-.15:0),y:tg.y+(short?rr(13,20):5),t0:t,t1:t+.5,stick:short};arrows.push(ar);
 a.lunges.push([t,0,.5]);if(!short)landing.push({t:t+.5,a:ar,shield:tg})}
archers.forEach((a,n)=>{for(let k=0;k<3;k++){if(k===2&&n%3)continue;on(5+k*.95+rr(0,.14),t=>volley(a,t))}});
front.forEach(f=>f.braces=[[4.3,8.3],[12.3,17.6]]);
bubble(folk[3],5.6,'화살이다!');bubble(folk[17],6.3,'아이고, 우리를 쏘네!');bubble(folk[30],7,'애야, 이리 와!');
folk.forEach(f=>{const t=5.3+rnd()*1.2;goRel(f,t,t+.8,(rnd()-.5)*12,-7-rnd()*15)});
box(8.4,10,'장비','형! 저 문 내가 부수겄슈!');
goRel(zhangfei,8.5,9.1,0,15);goRel(zhangfei,9.6,10.2,0,-15);
box(10,12.2,'유비','형님의 아들이 있는 성을 칠 수는 없네. 모두 물러나라!');
// the fall back: the folk move off north-east first; the host backs away rank by rank, the rear first, still facing the wall
folk.forEach(f=>{const t=12+rnd()*.8;on(t,()=>f.lock=null);goRel(f,t,t+4.2,120+rnd()*60,-165-rnd()*35)});
const back=(list,t0,d)=>list.forEach(e=>{const t=t0+rnd()*.5;goRel(e,t,t+1.3,(rnd()-.5)*5,-d*.45);goRel(e,t+1.7+rnd()*.2,t+3.1+rnd()*.3,(rnd()-.5)*6,-d*.55)});
back(rear,12.3,135);back([jianyong,...bows],12.5,127);back([liubei,zhangfei,zhaoyun],12.7,112);back(second,12.9,112);back(front,13.1,108);
folk.forEach(f=>{const t=16.7+rnd()*1.1;go(f,t,t+3,775+rnd()*150,384+rnd()*112)});
cam(12.5,120,250);cam(15.4,120,90);
bigs.push({t0:16,t1:17.8,text:'조조군이다!'});
cam(16.4,120,100);cam(17.8,120,120);cam(18.1,120,120);cam(19.9,-40,120);
// the first wave: two at the head for 장비 and 조운, two behind who take them on, seven on the west flank, four round the south corner
waveA[0].path=[[392,474]];waveA[1].path=[[388,428]];waveA[0].hp=waveA[1].hp=1;
waveA[2].path=[[352,486]];waveA[3].path=[[348,420]];waveA[2].duel=zhangfei;waveA[3].duel=zhaoyun;waveA[2].hp=waveA[3].hp=1e6;waveA[2].circ=1;waveA[3].circ=-1;
for(let i=4;i<11;i++){waveA[i].path=[[425,390+(i-4)*20]];waveA[i].near=70}
for(let i=11;i<15;i++){waveA[i].path=[[415,548],[470+(i-11)*45,545]];waveA[i].near=45}
waveA2.forEach((r,i)=>{r.path=[[330,180+i*8],[490+i*36,318]];r.near=95});
late.forEach((r,i)=>{r.path=[[300,250+i*20],[i%2?520:430,i%2?325:360]];r.near=90});
bubble(zhaoyun,17.8,'모두 주군을 호위하라!');
on(18,()=>{[[zhangfei,0],[zhaoyun,1]].forEach(([h,i])=>{h.think=heroThink;h.mode='hunt';h.foe=waveA[i];h.next=[waveA[i+2]];h.lock=null;waveA[i].duel=h})});
// 호위하라: west ends of the three ranks turn to the riders, the rear rank faces north with the bowmen in its gaps, the front
// rank holds the south, the middle of the second rank rings 유비
on(18.2,()=>{
 const set=(e,role,x,y,out,roam)=>{e.pf=rr(.78,1.22);e.role=e.role0=role;e.post={x,y};e.home={x,y};e.out=out;e.leash=30;e.eng=58;e.roam=roam;e.fights=true;e.think=guardThink;e.idleT=18.6;e.wait=1.5;e.lock=null;e.braces=null};
 const west=[...front.slice(0,3),...second.slice(0,3),...rear.slice(0,3)].sort((a,b)=>a.y-b.y);
 west.forEach((e,i)=>set(e,'west',462+(i%2)*5,388+i*15.5,WEST,true));
 front.slice(3).forEach((e,i)=>{set(e,'south',e.x+rr(-3,3),e.y+rr(-2,3),SOUTH,true);e.wait=.9+i*.2});
 second.slice(10).forEach((e,i)=>set(e,'east',738+i*5,430+i*22,EAST,true));rear.slice(9).forEach((e,i)=>set(e,'east',736-i*4,405+i*70,EAST,true));
 const ring=second.slice(3,10);ring.forEach((e,i)=>{set(e,'ring',e.x,e.y,0,false);e.leash=12;e.eng=30;e.ra=Math.atan2(e.y-liubei.y,e.x-liubei.x)});reRing();
 const line=[...rear.slice(3,9),...bows].sort((a,b)=>a.x-b.x),n=line.length;
 line.forEach((e,i)=>{const x=486+i*(228/(n-1)),y=385+(i%2)*3;if(bows.includes(e)){e.post={x,y:y+1};e.out=NORTH-.5;e.think=bowThink;e.anc={x:liubei.x,y:404};e.shotT=21;e.cd2=19.6+rnd();e.aimT=0;e.leash=14;e.lock=null;e.fights=true}else{set(e,'north',x,y,NORTH,true);e.wait=2+i*.35}});
 jianyong.post={x:liubei.x-4,y:407};jianyong.out=NORTH-.5;jianyong.think=bowThink;jianyong.anc={x:liubei.x,y:404};jianyong.shotT=21;jianyong.cd2=20+rnd();jianyong.aimT=0;jianyong.lock=null});
// the gate opens after ~5s of fighting; the 형주 foot march up the gate road and form behind the gate while their captains balk
cam(26.7,-40,120);cam(28.5,120,300);
const gate={t0:28,t1:29};
go(caizhong,27.6,28.4,578,WALL+17);go(caizhong,29.2,30,553,WALL+16);
box(28.2,30.2,'채모','성문을 열어라! 승상의 군사에 호응한다!');
sally.forEach((s,i)=>{const row=Math.floor(i/4);go(s,28.7+row*.3+rnd()*.2,32.3+row*.3+rnd()*.3,579+(i%4)*14,WALL+36+row*14)});
// the men left on the south face see the gate open: they fall back in on the south line and brace
front.slice(3).forEach(e=>on(29.3+rnd()*2.5,()=>{if(e.role==='south'&&e.alive&&!e.wounded){e.roam=false;if(!e.foe)e.post={x:e.home.x,y:e.home.y}}}));
on(32.6,()=>{const m=foot.filter(e=>e.role==='south'&&e.alive&&!e.wounded&&!e.foe).sort((a,b)=>a.x-b.x);m.forEach((e,i)=>{e.nextPost={x:600+(i-(m.length-1)/2)*17,y:522+(i%2)*4};e.nextT=32.3+rnd()*1.7;e.roam=false})});
bubble(balk1,30.4,'네? 장군?',2.4);bubble(balk2,31.8,'하지만…… 저기 형주 백성들이……',2.6);bubble(caimao,33.6,'닥쳐!!!!',1.8);
// 형주 foot pour out over the bridge and drive a wedge north-east between the upper-left fighting host and the lower-right folk escort
sally.forEach((s,i)=>on(34.6+Math.floor(i/4)*.42+(i%4)*.05,()=>{const w=i%2?1:-1,k=i>>1;s.think=seekThink;s.lock=null;s.spd=70;s.near=44;
 if(i<12){
  // wedge thrust right into the seam between the fighting host (x~480-660) and the folk escort (x~740-900)
  s.path=[[GATE+w*5,WALL+8,1],[GATE+w*5,MOAT-4,1],[665+k*11,548-(k%3)*12],[705+k*9,455+(k%4)*18]];
 }else{
  // eastern wing pushes into the southern & folk-side escort to break the line open
  s.path=[[GATE+w*5,WALL+8,1],[GATE+w*5,MOAT-4,1],[735+(i-12)*13,565-(i%3)*14],[775+(i-12)*11,485+(i%3)*16]];
  s.near=38;
 }}));
// (b) to stop the 형주 foot the men of the north line who are free run to the south line, and the bowmen with them.
// The wedge splits the line while Cao's riders press from the north-west, forcing the break-out.
on(35.4,t=>{
 const live=e=>e.alive&&!e.wounded,busy=e=>e.foe&&e.foe.alive&&dist(e,e.foe)<reach(e,e.foe)+8;
 const north=foot.filter(e=>live(e)&&e.role==='north'),move=north.filter(e=>!busy(e)).sort((a,b)=>b.x-a.x);
 const keep=move.splice(0,2);keep.forEach((e,i)=>{e.post=e.home={x:652+i*46,y:386};e.roam=false});
 north.forEach(e=>{if(!move.includes(e)){e.thin=true;e.roam=false}});
 move.forEach((e,i)=>{e.role='south';e.roam=false;e.out=SOUTH;e.spd=82;e.nextPost={x:625+(i-(move.length-1)/2)*26,y:504};e.nextT=t+.1+rnd()*1.1});
 const n=foot.filter(e=>live(e)&&e.role==='south').length;
 bows.filter(e=>e.alive).forEach((e,i)=>{e.post={x:600+(i%2?1:-1)*(n*5+34+(i>>1)*16),y:522};e.anc={x:e.post.x,y:e.post.y};e.out=SOUTH;e.shotT=t+4});
 jianyong.post={x:liubei.x+4,y:liubei.y+38};jianyong.anc={x:jianyong.post.x,y:jianyong.post.y};jianyong.out=SOUTH;jianyong.shotT=t+5});
on(37.5,()=>foot.forEach(e=>{if(e.thin&&e.alive&&!e.wounded)e.doomed=true}));
bandB.forEach((r,i)=>{r.path=[[320,185+i*9],[i<4?405:470+(i-4)*40,i<4?385+i*28:330]];r.near=120});
bandC.forEach((r,i)=>{r.path=[[300,250+i*12],[i%2?470+i*14:500+i*22,i%2?400+i*10:340]];r.near=130});
bandD.forEach((r,i)=>{r.path=[[520+i*26,330+(i%3)*45],[760+i*30,415+(i%3)*36]];r.near=140});
liubei.think=(e,t)=>{postThink(e,t);e.gx+=pushAt(t)};
cam(34.9,120,300);cam(38.2,150,150);cam(43.8,300,140);
let southMan=null;
on(36,()=>{
 const byX=[...folk].sort((a,b)=>a.x-b.x);const slow=byX.filter((f,i)=>i<20&&i%2===0);
 const speakers=[byX[3],byX[38]];speakers.forEach(f=>f.safe=true);bubble(speakers[0],42.2,'살려 주세요!');bubble(speakers[1],43.2,'엄마!');
 let ks=0,ss=0;
 folk.forEach((f,i)=>{f.think=folkThink;f.bias=rr(-1.1,.75);f.spd=rr(50,64);
  f.fdx=rr(-20,85);f.fdy=rr(-110,110);
  if(!f.safe&&slow.includes(f)){f.spd=34;f.bias=rr(-.6,.6);return}
  if(!f.safe&&i%7===3&&ss<6){ss++;f.south=f.safe=true;f.spd=90;f.sx=f.x+rr(-10,10);f.sy=540+rr(0,10);f.kx0=850+rr(0,70);f.ky0=420+rr(0,50);if(!southMan)southMan=f}
  if(f.south||(i%3===0&&ks<15)){if(!f.south){f.knot=true;ks++}f.joinT=48.1+rnd()*.5;f.tx=rr(40,125);f.ty=rr(-45,45)}})});
// the free men gather again in a line before the folk and hold there
on(39.7,t=>{const xs=folkLive.map(f=>f.x).sort((a,b)=>a-b),x0=xs[Math.floor(xs.length*.15)]-12;
 const free=foot.filter(e=>e.alive&&!e.wounded&&e.think===guardThink&&e.role!=='ring'&&!(e.foe&&e.foe.alive&&dist(e,e.foe)<reach(e,e.foe)+8)).sort((a,b)=>b.x-a.x).slice(0,8).sort((a,b)=>a.y-b.y);
 free.forEach((e,i)=>{e.role='screen';e.roam=false;e.out=WEST;e.pf=0;e.leash=26;e.eng=62;e.nextPost={x:x0-(i%2)*7,y:390+i*(108/Math.max(1,free.length-1))};e.nextT=t+rnd()*.9})});
bubble(zhangfei,20,'덤벼라, 이놈들아!',2);
bubble(liubei,20.8,'좌군은 두텁게 싸워라!',2);
bubble(zhaoyun,22,'대열을 지켜라!',1.8);
on(35.45,()=>{const m=foot.filter(e=>e.alive&&!e.wounded&&e.role==='south'&&e.y>492&&e.x>520).sort((a,b)=>a.x-b.x);if(m.length<3)return;
 bubble(m[0],35.5,'형주군이 공격한다!',1.3);bubble(m[m.length-1],37.0,'뒤에서 온다!',1.3);bubble(m[m.length>>1],38.5,'대비하라!',1.3)});
bubble(liubei,35.8,'궁병은 다리를 겨눠라!',1.9);
bubble(zhangfei,37.8,'겁먹지 말어! 장익덕이 여기 있슈!',2);
bubble(liubei,39.2,'우측으로 조조군이 또 온다!',1.8);
bubble(zhaoyun,40.8,'주군 곁을 떠나지 마라!',1.9);
bubble(liubei,41.6,'백성들을 안쪽으로 들여라!',1.5);
on(42.5,()=>{const m=foot.filter(e=>e.alive&&!e.wounded&&e.x>620).sort((a,b)=>b.x-a.x);if(m.length>=2){bubble(m[0],42.6,'진열이 갈라진다!',1.6);bubble(m[1],44.0,'형주군이 파고든다!',1.6)}});
bubble(zhangfei,44.5,'다들 버텨유! 한 놈도 못 넘어와!',1.6);
bubble(zhangfei,46.2,'형! 도망쳐!');
bubble(liubei,47.2,'백성을 지켜라, 후퇴하라!',2.4);
// the break-out east: infantry 유비 fights alongside the folk, soldiers gradually scatter while fending off pursuing riders & 형주 foot
on(47.8,()=>{
 liubei.bx=liubei.x;liubei.by=liubei.y;liubei.think=liubeiThink;
 sally.forEach(s=>{if(s.alive){s.spd=88;s.path=[]}});
 riders.forEach(r=>{if(r.alive){r.spd=Math.max(r.spd,132)}});
 const men=[...foot,...bows].filter(e=>e.alive);const near=e=>dist(e,liubei)-(bows.includes(e)||e.wounded?300:0);men.sort((a,b)=>near(a)-near(b));
 const inner=men.slice(0,8).sort((a,b)=>Math.atan2(a.y-liubei.y,a.x-liubei.x)-Math.atan2(b.y-liubei.y,b.x-liubei.x));
 const a0=inner.length?Math.atan2(inner[0].y-liubei.y,inner[0].x-liubei.x):0;
 inner.forEach((e,i)=>{const a=a0+i/inner.length*6.283;e.off=[Math.cos(a)*34,Math.sin(a)*32];e.sdx=rr(-24,28);e.sdy=rr(-55,55)});
 const tail=men.slice(8).sort((a,b)=>b.x-a.x);let cols=0;
 tail.forEach((e,i)=>{const c=Math.floor(i/5),r=i%5;cols=c+1;e.off=[-52-c*16-(r%2)*7+rr(-5,5),-34+r*17+rr(-5,5)];e.sdx=rr(-65,30);e.sdy=(r-2)*34+rr(-28,28)});
 men.forEach(e=>{const eng=e.foe&&e.foe.alive&&dist(e,e.foe)<reach(e,e.foe)+8;e.goT=47.9+rnd()*.5+(eng?rr(.6,1.6):0)+dist(e,liubei)/260;e.think=runThink;e.leash=null;e.role=e.role||'bow';if(e.wounded)e.goT=47.9});
 jianyong.off=[-18,12];jianyong.sdx=10;jianyong.sdy=14;jianyong.goT=48;jianyong.think=runThink;
 zhangfei.off=[-90-cols*15,24];zhangfei.eng=105;zhangfei.out=WEST;zhangfei.spd=122;
 zhaoyun.off=[-82-cols*15,-28];zhaoyun.eng=105;zhaoyun.out=WEST-.5;zhaoyun.spd=128;
 // chaotic fighting-retreat speech bubbles from soldiers and folk
 const liveMen=men.filter(e=>e.alive&&!e.wounded);
 const liveFolk=folk.filter(f=>f.alive);
 const mSay=[[48.6,'주군, 어서 가십시오!'],[49.8,'막아라! 백성이 먼저다!'],[52.6,'뒤가 뚫렸다!'],[54.2,'흩어지지 마라!'],[56.8,'여기서 막는다!'],[58.4,'조조군이 따라붙는다!']];
 mSay.forEach(([tm,tx],k)=>{if(liveMen[k%liveMen.length])bubble(liveMen[k%liveMen.length],tm,tx,1.7)});
 const fSay=[[49.2,'이쪽 길이야!'],[50.6,'아이 손 놓지 마!'],[52.0,'살려 주세요!'],[53.4,'짐은 버려! 빨리!'],[55.0,'어디로 가야 해!'],[56.2,'장군님, 이쪽도!'],[57.8,'따라와, 멈추지 마!']];
 fSay.forEach(([tm,tx],k)=>{if(liveFolk[(k*3)%liveFolk.length])bubble(liveFolk[(k*3)%liveFolk.length],tm,tx,1.7)});
 bubble(liubei,51.2,'놓치지 마라, 함께 간다!',1.9);
 bubble(zhaoyun,55.5,'주군! 동쪽으로 빠지십시오!',1.9)});
on(48.1,()=>{waveA[3].hp=1;zhaoyun.next=[]});
on(48.6,()=>{waveA[2].hp=1;zhangfei.next=[]});
// the archers on the wall follow the fight along the parapet
archers.forEach(a=>{const t=38+rnd()*2;goRel(a,t,t+5,70+rnd()*10,0);goRel(a,48.5+rnd(),56,60,0)});
cam(47.8,300,140);cam(58.5,720,110);
// ---- run it ------------------------------------------------------------------------------------------------------
const pushed=[...foot,...bows,jianyong];
const N=ents.length,RX=new Float32Array(NF*N),RY=new Float32Array(NF*N),RF=new Float32Array(NF*N),RB=new Uint8Array(NF*N);
todo.sort((a,b)=>a[0]-b[0]);
function separate(){
 for(let i=0;i<N;i++){const a=ents[i];if(!a.alive)continue;for(let j=i+1;j<N;j++){const b=ents[j];if(!b.alive)continue;
  const dx=b.x-a.x,dy=b.y-a.y;const min=a.r+b.r;if(dx>min||dx<-min||dy>min||dy<-min)continue;
  const same=a.side===b.side||(a.side!=='jing'&&a.side!=='wei'&&b.side!=='jing'&&b.side!=='wei');
  const m=same?min*.92:min;let d=Math.hypot(dx,dy);if(d>=m)continue;let ux,uy;if(d<.01){ux=Math.cos(a.ph);uy=Math.sin(a.ph);d=0}else{ux=dx/d;uy=dy/d}
  const p=(m-d)*(same?.5:1),wa=b.mass/(a.mass+b.mass),wb=1-wa;a.x-=ux*p*wa;a.y-=uy*p*wa;b.x+=ux*p*wb;b.y+=uy*p*wb}}}
function bounds(e,t){
 if(e.side!=='jing'){if(e.y>MOAT-e.r)e.y=MOAT-e.r;return}
 if(!e.sally)return;
 if(t<gate.t1&&e.y<WALL+12)e.y=WALL+12;
 if(e.y<MOAT-2)e.out=true;
 if(e.out&&e.y>MOAT-e.r-1&&Math.abs(e.x-GATE)>8)e.y=MOAT-e.r-1;
 if(e.y<WALL+10&&e.y>MOAT-e.r)e.x=Math.max(GATE-8,Math.min(GATE+8,e.x))}
for(let k=0;k<25;k++)separate();
let ti=0;
for(let f=0;f<NF;f++){const t=f*DT-D;
 while(ti<todo.length&&todo[ti][0]<=t)todo[ti++][1](t);
 while(landing.length&&landing[0].t<=t){const l=landing.shift();
  if(l.shield){shields.push({e:l.shield,t0:t-.08,t1:t+.3});l.shield.ky-=14}
  else if(l.c&&l.c.alive&&Math.hypot(l.c.x-l.a.x,l.c.y-l.a.y)<11){l.a.stick=false;sparks.push({t,x:l.a.x,y:l.a.y,k:1});l.c.hp-=2;if(l.c.hp<=0&&l.c.hp>-50&&arrowKills<7){arrowKills++;fell(l.c,t)}else{l.c.kx-=20}}}
 landing.sort((a,b)=>a.t-b.t);
 hostile=ents.filter(e=>e.alive&&t>=e.start&&(e.side==='wei'||(e.sally&&e.out)));
 weiLive=hostile.filter(c=>c.ride);folkLive=folk.filter(f=>f.alive);
 const dp=pushAt(t)-pushAt(t-DT);if(dp>0)for(const e of pushed){if(!e.alive)continue;const d=dp*(e.pf==null?1:e.pf);if(e.post)e.post.x+=d;if(e.home&&e.home!==e.post)e.home.x+=d;if(e.anc)e.anc.x+=d;if(e.nextT&&e.nextPost)e.nextPost.x+=d}
 friends=ents.filter(e=>e.alive&&(e.side==='shu'||e.side==='folk'));
 prey=ents.filter(e=>e.alive&&!e.wounded&&e.side==='shu'&&((!e.plot&&(e.fights||e.run||(e.hero&&e.mode==='cover')))||(e===liubei&&t>=47.8)));
 for(const e of ents)e.natt=0;for(const e of ents)if(e.alive&&e.foe)e.foe.natt++;
 for(const e of ents){if(e.alive)e.think(e,t)}
 for(const e of ents){if(!e.alive)continue;
  const dx=e.gx-e.x,dy=e.gy-e.y,d=Math.hypot(dx,dy);let tx=0,ty=0;if(d>.01){const sp=Math.min(e.vmax,d*5);tx=dx/d*sp;ty=dy/d*sp}
  e.vx+=(tx-e.vx)*.22+e.kx;e.vy+=(ty-e.vy)*.22+e.ky;e.kx=e.ky=0;e.x+=e.vx*DT;e.y+=e.vy*DT;
  let ft=e.faceT;if(ft==null)ft=Math.hypot(e.vx,e.vy)>14?Math.atan2(e.vy,e.vx):e.face;
  let da=ft-e.face;while(da>Math.PI)da-=6.2832;while(da<-Math.PI)da+=6.2832;e.face+=da*.25}
 separate();separate();
 for(const e of ents)if(e.alive)bounds(e,t);
 for(const e of ents){const o=f*N+e.id;RX[o]=e.x;RY[o]=e.y;RF[o]=e.face;RB[o]=(e.brace?1:0)|(e.wounded?2:0)}}
const drawOrder=[...ents].sort((a,b)=>(a.name?1:0)-(b.name?1:0));
// ---- drawing ----------------------------------------------------------------------------------------------------
function camAt(t){let a=cams[0];for(const c of cams){if(c[0]<=t)a=c}const i=cams.indexOf(a),b=cams[i+1];if(!b)return[a[1],a[2]];let u=(t-a[0])/(b[0]-a[0]);u=Math.max(0,Math.min(1,u));u=u<.5?2*u*u:1-Math.pow(-2*u+2,2)/2;return[a[1]+(b[1]-a[1])*u,a[2]+(b[2]-a[2])*u]}
// where a man is drawn at time t: the record, plus the short lunge of a blow
function pos(e,t){const tt=Math.min(t,e.die)+D,f=Math.max(0,Math.min(NF-2,Math.floor(tt/DT))),u=Math.max(0,Math.min(1,tt/DT-f)),o=f*N+e.id,p=o+N;
 let x=RX[o]+(RX[p]-RX[o])*u,y=RY[o]+(RY[p]-RY[o])*u;
 for(let i=e.lunges.length-1;i>=0;i--){const l=e.lunges[i];if(l[0]>t)continue;if(t-l[0]>.24)break;const s=Math.sin((t-l[0])/.24*Math.PI)*5;x+=l[1]*s;y+=l[2]*s;break}
 return[x,y,RF[o],RB[o]]}
function drawMap(){
 cx.fillStyle='#86a95f';cx.fillRect(-500,-500,2400,2000);
 cx.fillStyle='#c9b48a';cx.fillRect(GATE-12,-500,24,WALL-480);
 cx.fillStyle='#4f7fb8';cx.fillRect(-500,WALL-34,2400,18);
 cx.fillStyle='#a07a4a';cx.fillRect(GATE-14,WALL-36,28,22);
 cx.fillStyle='#bdb7aa';cx.fillRect(-500,WALL+4,2400,600);
 cx.fillStyle='#8d877b';cx.fillRect(-500,WALL-12,2400,16);
 cx.fillStyle='#6f695e';for(let x=-500;x<1900;x+=14)cx.fillRect(x,WALL-15,8,4);
 cx.fillStyle='#d8d2c4';cx.fillRect(GATE-60,WALL+40,120,500);
 cx.fillStyle='#555';cx.font='bold 22px sans-serif';cx.textAlign='center';cx.fillText('양 양 성',GATE+250,WALL+90);
 cx.font='13px sans-serif';cx.fillStyle='#244';cx.fillText('해자',GATE+300,WALL-22);
 cx.fillStyle='#3d4a2a';cx.fillText('↑ 신야·번성 쪽(북)',GATE,-20);cx.fillText('↖ 북서쪽',60,40);cx.fillText('동쪽 → 강릉으로 도는 길',1050,560);
}
function drawGate(t){const u=Math.max(0,Math.min(1,(t-gate.t0)/(gate.t1-gate.t0)));cx.fillStyle='#5b4632';cx.fillRect(GATE-22,WALL-13,44,18);cx.fillStyle='#2a2018';cx.fillRect(GATE-18,WALL-12,36,16);cx.fillStyle='#8b5a2b';const w=18*(1-u);cx.fillRect(GATE-18,WALL-12,w,16);cx.fillRect(GATE+18-w,WALL-12,w,16)}
function draw(T){const t=T-D;
 const[camx,camy]=camAt(t);cx.save();cx.clearRect(0,0,W,H);cx.translate(-camx,-camy);
 drawMap();drawGate(t);
 for(const e of ents){if(t<e.die)continue;const[x,y]=pos(e,t);cx.strokeStyle='#4448';cx.lineWidth=2;const r=e.r*.8;cx.beginPath();cx.moveTo(x-r,y-r);cx.lineTo(x+r,y+r);cx.moveTo(x+r,y-r);cx.lineTo(x-r,y+r);cx.stroke()}
 for(const a of arrows){if(t<a.t0)continue;if(t<a.t1){const u=(t-a.t0)/(a.t1-a.t0),v=Math.max(0,u-16/(Math.hypot(a.x-a.x0,a.y-a.y0)||1));cx.strokeStyle='#111';cx.lineWidth=2.2;cx.beginPath();cx.moveTo(a.x0+(a.x-a.x0)*v,a.y0+(a.y-a.y0)*v);cx.lineTo(a.x0+(a.x-a.x0)*u,a.y0+(a.y-a.y0)*u);cx.stroke()}
  else if(a.stick&&t<a.t1+9){const d=Math.hypot(a.x-a.x0,a.y-a.y0)||1;cx.strokeStyle='#3339';cx.lineWidth=1.5;cx.beginPath();cx.moveTo(a.x,a.y);cx.lineTo(a.x-(a.x-a.x0)/d*7,a.y-(a.y-a.y0)/d*7);cx.stroke()}}
 for(const e of drawOrder){if(t>=e.die)continue;const[x,y,fa,fl]=pos(e,t);const hurt=fl&2;
  cx.globalAlpha=hurt?.55:1;cx.beginPath();cx.arc(x,y,e.r,0,6.283);cx.fillStyle=C[e.side];cx.fill();cx.lineWidth=e.ride?3:1;cx.strokeStyle=e.ride?'#00000099':'#00000066';cx.stroke();cx.globalAlpha=1;
  if(hurt){cx.strokeStyle='#b3261e';cx.lineWidth=1.5;cx.beginPath();cx.moveTo(x-3,y);cx.lineTo(x+3,y);cx.moveTo(x,y-3);cx.lineTo(x,y+3);cx.stroke()}
  else if(e.side!=='folk'){cx.strokeStyle='#000b';cx.lineWidth=e.ride?2.5:2;cx.beginPath();cx.moveTo(x+Math.cos(fa)*(e.r-1),y+Math.sin(fa)*(e.r-1));cx.lineTo(x+Math.cos(fa)*(e.r+(e.ride?5:3.5)),y+Math.sin(fa)*(e.r+(e.ride?5:3.5)));cx.stroke()}
  if(fl&1){cx.strokeStyle='#f5e6a0';cx.lineWidth=2.5;cx.beginPath();cx.arc(x,y,e.r+2.5,fa-.95,fa+.95);cx.stroke()}
  if(e===liubei){cx.lineWidth=2;cx.strokeStyle='#f2c94c';cx.beginPath();cx.arc(x,y,e.r+3,0,6.283);cx.stroke()}
  if(e.name){cx.fillStyle='#fff';cx.font='bold 10px sans-serif';cx.textAlign='center';cx.textBaseline='middle';cx.fillText(e.name,x,y+.5)}}
 for(const s of shields){if(t<s.t0||t>s.t1||t>=s.e.die)continue;const[x,y,fa]=pos(s.e,t);cx.strokeStyle='#fff3b0';cx.lineWidth=3.5;cx.beginPath();cx.arc(x,y,s.e.r+3,fa-1.1,fa+1.1);cx.stroke()}
 for(const s of sparks){if(t<s.t||t>s.t+.16)continue;cx.strokeStyle=s.k?'#ffd84a':'#fffbe0';cx.lineWidth=s.k?2.5:1.8;const R=s.k?8:5.5;for(let i=0;i<4;i++){const an=i*1.57+s.x;cx.beginPath();cx.moveTo(s.x-Math.cos(an)*R,s.y-Math.sin(an)*R);cx.lineTo(s.x+Math.cos(an)*R,s.y+Math.sin(an)*R);cx.stroke()}}
 for(const b of bubbles){if(t<b.t0||t>b.t1||t>=b.e.die)continue;const[x,y]=pos(b.e,t);cx.font='13px sans-serif';const w=cx.measureText(b.text+(b.prop?'  (제안)':'')).width+14;const bx=Math.min(Math.max(x-w/2,camx+4),camx+W-w-4),by=y-b.e.r-30;cx.fillStyle=b.prop?'#fff1e0':'#fff';cx.strokeStyle=b.prop?'#c0602a':'#333';cx.lineWidth=1.5;cx.beginPath();cx.roundRect(bx,by,w,22,6);cx.fill();cx.stroke();cx.beginPath();cx.moveTo(x-4,by+22);cx.lineTo(x,y-b.e.r-2);cx.lineTo(x+4,by+22);cx.fill();cx.fillStyle='#222';cx.textAlign='left';cx.textBaseline='middle';cx.fillText(b.text+(b.prop?'  (제안)':''),bx+7,by+11)}
 cx.restore();
 for(const g of bigs){if(t<g.t0||t>g.t1)continue;const u=(t-g.t0)/(g.t1-g.t0);cx.globalAlpha=Math.min(1,(1-u)*3);cx.font=`bold ${54+u*10}px sans-serif`;cx.textAlign='center';cx.textBaseline='middle';cx.lineWidth=6;cx.strokeStyle='#000';cx.strokeText(g.text,W/2,150-u*20);cx.fillStyle='#ffe9a8';cx.fillText(g.text,W/2,150-u*20);cx.globalAlpha=1}
 for(const b of boxes){if(t<b.t0||t>=b.t1)continue;cx.font='16px sans-serif';let lines=[b.text];
  if(cx.measureText(b.text).width>W-120){let k=b.text.indexOf(' ',b.text.length/2-4);if(k<0)k=b.text.length>>1;lines=[b.text.slice(0,k),b.text.slice(k+1)]}
  const h=lines.length>1?88:64;cx.fillStyle='#1f2a1ee8';cx.fillRect(40,12,W-80,h);cx.strokeStyle='#c9b07a';cx.strokeRect(40,12,W-80,h);cx.fillStyle='#f2c94c';cx.font='bold 15px sans-serif';cx.textAlign='left';cx.textBaseline='top';cx.fillText(b.who,58,20);
  if(b.prop){const w=cx.measureText(b.who).width;cx.fillStyle='#e0a070';cx.font='13px sans-serif';cx.fillText('(제안 — 승낙 전)',58+w+8,21)}
  cx.fillStyle='#fff';cx.font='16px sans-serif';lines.forEach((l,n)=>cx.fillText(l,58,44+n*23))}
 if(t>SEND-1.2){cx.fillStyle=`rgba(0,0,0,${Math.min(1,(t-SEND+1.2)/1.2)})`;cx.fillRect(0,0,W,H)}
}
// ---- controls -------------------------------------------------------------------------------------------------
const beats=[[0,'유비: 백성만이라도 성에 들여보내 주시오'],[4.8,'채모(제안): 백성을 앞세워 성문을 열게 하려는 수작'],[7.6,'유비(제안): 아니오! 백성만이오!'],[9.6,'채모: 쏴라! — 화살이 나란히, 앞줄이 방패로 받음'],[14.6,'장비: 형! 저 문 내가 부수겄슈!'],[16.2,'유비: 모두 물러나라! — 성벽을 본 채 북쪽으로'],[22.2,'"조조군이다!" — 화면은 유비 쪽, 백성은 유비군 뒤(동쪽)로 숨음'],[24,'조운: 모두 주군을 호위하라! — 화면이 뛰쳐나가는 장비·조운을 따라 서쪽으로'],[26.2,'장비·유비·조운의 독려와 지휘(말풍선)'],[27.9,'화면이 성문으로 옮겨 감 — 성문이 열림'],[29.4,'채모: 성문을 열어라!'],[31.6,'형주병 반문 — 채모: 닥쳐!!!!'],[35.8,'형주병이 다리를 건너 나옴 — 화면이 그 무리를 따라 유비 쪽으로 돌아옴'],[36.7,'유비군 병사: 형주군이 공격한다! / 뒤에서 온다! / 대비하라!'],[37.6,'조조 기병이 몰아붙임(증원 합류) — 유비군이 맞선 채 동쪽으로 밀림, 화면은 유비 중심'],[40.9,'손 빈 병사들이 백성 앞에 다시 줄을 세워 막음'],[41.7,'밀린 전선이 백성 무리에 닿아 뒤섞임 — 기병이 병사·백성을 가리지 않고 침'],[44.4,'장비: 형! 도망쳐!'],[45.4,'유비: 백성을 지켜라, 후퇴하라!'],[46,'동쪽으로 빠짐 — 장비·조운은 꼬리에서 계속 싸움']];
const ol=document.getElementById('beats');beats.forEach(([t,s])=>{const li=document.createElement('li');li.textContent=`${t.toFixed(1)}s  ${s}`;li.onclick=()=>{T=t;};li.dataset.t=t;ol.appendChild(li)});
let T=0,speed=1,playing=true,last=performance.now();
const hm=location.hash.match(/t=([\d.]+)/);if(hm){T=+hm[1];playing=false}
const seek=document.getElementById('seek'),tl=document.getElementById('time'),pb=document.getElementById('play');
if(!playing)pb.textContent='▶ 재생';
seek.oninput=()=>{T=+seek.value};pb.onclick=()=>{playing=!playing;pb.textContent=playing?'⏸ 멈춤':'▶ 재생'};
document.querySelectorAll('[data-sp]').forEach(b=>b.onclick=()=>speed=+b.dataset.sp);
function frame(now){const dt=(now-last)/1000;last=now;if(playing){T+=dt*speed;if(T>END)T=0}seek.value=T;tl.textContent=T.toFixed(1)+'s';
 let cur=null;ol.querySelectorAll('li').forEach(li=>{li.classList.remove('now');if(+li.dataset.t<=T)cur=li});if(cur)cur.classList.add('now');draw(T);requestAnimationFrame(frame)}
requestAnimationFrame(frame);
