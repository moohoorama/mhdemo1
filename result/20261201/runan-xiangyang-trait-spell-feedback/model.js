// ver5 엔진 식: 전투 수치 = ⌊계수×(레벨+10)×(400/(140−능력치)+병종 보너스+장비 보너스)⌋ (rules.go baseStats)
const tier = L => L < 20 ? 0 : L < 40 ? 1 : 2;
const KIND = {
  infantry: {name:'보병', mind:[5,5,5], hp:[18,19,20], armor:true},
  cavalry:  {name:'기병', mind:[4,4,4], hp:[14,15,16], armor:true},
  archer:   {name:'궁병', mind:[5,5,5], hp:[14,15,16], armor:true},
  scholar:  {name:'서생', mind:[13,15,17], hp:[13,14,15], armor:false}, // 서생·책사·군사 정신 12/14/16 + 죽선 1
};
const stat = (L, a, b, k=1) => Math.floor(k*(L+10)*(400/(140-a)+b));
function unit(kind, L, int, charm=60) {
  const K = KIND[kind], t = tier(L);
  return {kind, L, int, mind: stat(L, int, K.mind[t]), hp: stat(L, charm, K.hp[t] + (K.armor ? t+1 : 0), 3),
          intMind: stat(L, int, 10)}; // 병종과 상관없는 '지력 정신'
}
const ward = int => 1 - Math.min(Math.max((int-40)/150, 0), 1); // 지력 보정(지금 엔진, combat.go MagicWard)
const HEAL = {
  H0: {name:'현행', f:'정신력 × 계수', v:(c,L)=>c.mind},
  H1: {name:'상수 + 정신력/2', f:'(180 + 정신력/2) × 계수', v:(c,L)=>180 + c.mind/2},
  H2: {name:'레벨 + 정신력/2', f:'((레벨+10)×9 + 정신력/2) × 계수', v:(c,L)=>(L+10)*9 + c.mind/2},
  H3: {name:'레벨 + 지력/2', f:'((레벨+10)×9 + 지력 정신/2) × 계수 — 지력 정신은 병종 보너스 대신 10을 넣은 정신력', v:(c,L)=>(L+10)*9 + c.intMind/2},
};
const DMG = {
  D0: {name:'현행', f:'시전자 정신력 − 대상 정신력 + (레벨+10)×10', v:(c,t,L)=>c.mind - t.mind + (L+10)*10},
  D1: {name:'대상은 지력으로 버팀', f:'시전자 정신력 − 대상 지력 정신 + (레벨+10)×10', v:(c,t,L)=>c.mind - t.intMind + (L+10)*10},
  D2: {name:'정신력·지력 정신 중 큰 쪽으로 버팀', f:'시전자 정신력 − max(대상 정신력, 대상 지력 정신) + (레벨+10)×10', v:(c,t,L)=>c.mind - Math.max(t.mind, t.intMind) + (L+10)*10},
  D3: {name:'지력으로 버팀 + 차이 절반', f:'(레벨+10)×10 + (시전자 정신력 − 대상 지력 정신)/2', v:(c,t,L)=>(L+10)*10 + (c.mind - t.intMind)/2},
};
const healOf = (k, c, L, coef=1.5) => Math.floor(HEAL[k].v(c,L)*coef);
const dmgOf = (k, c, t, L, coef=1) => Math.floor(Math.max(1, DMG[k].v(c,t,L))*coef*1.5*ward(t.int));
if (typeof module !== 'undefined') module.exports = {unit, HEAL, DMG, healOf, dmgOf, ward, KIND};
