// Exercise the offline viewer script with a minimal DOM. No browser or network.
const assert = require('node:assert/strict');
const fs = require('node:fs');
const vm = require('node:vm');
const html = fs.readFileSync(__dirname+'/review.html','utf8');
class Element {
  constructor(tag) {
    this.tag=tag;
    this.children=[];
    this.value='';
    this.dataset={};
    this.classList={toggle(){}};
  }
  append(...els) {this.children.push(...els)}
  add(el) {this.append(el)}
  replaceChildren(...els) {this.children=els}
}
const nodes = Object.fromEntries([...html.matchAll(/ id="(\w+)"/g)].map(m=>[m[1],new Element(m[1])]));
const document={getElementById:id=>nodes[id],createElement:tag=>new Element(tag),querySelectorAll:()=>[]};
const ctx=vm.createContext({document,Option:Element,window:{scrollTo(){}},location:{hash:'#Chase'}});
const js=html.split('<script>')[1].split('</script>')[0];
vm.runInContext(js,ctx);
assert.equal(nodes.cases.value,'Chase');
const lessons=['Rume','Eight','Vers','Za','Twins','Edge','Quiet','Knive','Ten','K','One','Luck','Hook','Draw','Zests','Trap','Triple','Pair','Space','Four','Twenty','Chase','Blank','Cross'];
lessons.push('Funs','Ban','Onus','Giant','Hirple','Oche','Doek','Deid','Discal','Fixt');
lessons.push('Gordita','GorditaEight');
for(const key of lessons){
  nodes.cases.value=key;
  nodes.cases.onchange({target:nodes.cases});
  assert.equal(nodes.changeScore.hidden,!['Za','Vers'].includes(key));
  assert.equal(nodes.coach.hidden,true);
  assert.equal(nodes.feedback.hidden,true);
  assert.equal(nodes.board.children.length,256);
  nodes.list.children[0].onclick();
  nodes.reveal.onclick();
  if (lessons.includes(key)) {
    assert.equal(nodes.coach.hidden,false);
    assert.ok(nodes.shortcuts.children.length>=({Gordita:3,GorditaEight:3,Fixt:2,Discal:2,Deid:2,Doek:3,Oche:3,Hirple:3,Giant:6,Rume:4,Eight:3,Vers:3,Za:2,Twins:2,Edge:2,Quiet:2,Knive:3,Ten:2,K:3,One:3,Luck:4,Hook:2,Twenty:3}[key]??5));
    if(key.startsWith('Gordita')){
      const orig=key==='Gordita';
      assert.equal(nodes.us.textContent,323);
      assert.equal(nodes.opp.textContent,orig?295:280);
      assert.ok(nodes.source.textContent.includes('2025'));
      assert.deepEqual(nodes.feedback.children.slice(1,4).map(x=>x.children[2].textContent),
                       orig?['96.80%','90.32%','64.22%']:['99.97%','92.28%','74.15%']);
      nodes.coach.children.at(-3).onclick();
      assert.equal(nodes.cases.value,orig?'GorditaEight':'Gordita');
      assert.equal(nodes.coach.hidden,true);
      nodes.reveal.onclick();
      nodes.coach.children.at(-3).onclick();
      assert.equal(nodes.cases.value,key);
      nodes.reveal.onclick();
    }
    if(key==='Fixt'){
      assert.equal(nodes.us.textContent,401);
      assert.deepEqual(nodes.feedback.children.slice(1,3).map(x=>x.children[2].textContent),['5.37%','49.88%']);
    }
    if(key==='Discal'){
      assert.equal(nodes.us.textContent,347);
      assert.deepEqual(nodes.feedback.children.slice(1,3).map(x=>x.children[2].textContent),['10.63%','6.13%']);
    }
    if(key==='Deid'){
      assert.equal(nodes.us.textContent,403);
      assert.deepEqual(nodes.feedback.children.slice(1,3).map(x=>x.children[2].textContent),['0.00%','21.07%']);
    }
    if(key==='Doek'){
      assert.equal(nodes.us.textContent,342);
      assert.deepEqual(nodes.feedback.children.slice(1,4).map(x=>x.children[2].textContent),['7.88%','21.40%','34.47%']);
    }
    if(key==='Oche'){
      assert.equal(nodes.us.textContent,216);
      assert.deepEqual(nodes.feedback.children.slice(1,4).map(x=>x.children[2].textContent),['54.77%','58.13%','60.98%']);
    }
    if(key==='Giant'){
      assert.equal(nodes.us.textContent,434);
      assert.deepEqual(nodes.feedback.children.slice(1,7).map(x=>x.children[2].textContent),['-2 final','-6 final','+0 final','-1 final','+1 final','+1 final']);
    }
    if(key==='Hirple'){
      assert.equal(nodes.us.textContent,457);
      assert.deepEqual(nodes.feedback.children.slice(1,4).map(x=>x.children[2].textContent),['≤ +3','≤ -5','+6 final']);
    }
    if(key==='Onus'){
      assert.equal(nodes.us.textContent,335);
      assert.equal(nodes.opp.textContent,372);
      assert.deepEqual(nodes.feedback.children.slice(1,4).map(x=>x.children[2].textContent),['2.00%','28.17%','54.52%']);
    }
    if(key==='Ban'){
      assert.equal(nodes.us.textContent,477);
      assert.equal(nodes.opp.textContent,490);
      assert.deepEqual(nodes.feedback.children.slice(1,6).map(x=>x.children[2].textContent),['-5 final','+1 final','+0 final','+19 final','+15 final']);
    }
    if(key==='Funs'){
      assert.equal(nodes.us.textContent,401);
      assert.equal(nodes.opp.textContent,427);
      assert.deepEqual(nodes.feedback.children.slice(1,6).map(x=>x.children[2].textContent),['-16 final','-17 final','+1 final','-13 final','+9 final']);
    }
    if(key==='Rume'){
      assert.equal(nodes.us.textContent,406);
      assert.equal(nodes.opp.textContent,436);
      assert.equal(nodes.history.children.length,0);
      assert.deepEqual(nodes.feedback.children.slice(1,5).map(x=>x.children[2].textContent),['-5 final','-9 final','-4 final','+5 final']);
    }
    if(key==='Vers'){
      const chances=()=>nodes.feedback.children.slice(1,4).map(x=>x.children[2].textContent);
      assert.equal(nodes.us.textContent,227);
      assert.equal(nodes.history.children.length,0);
      assert.deepEqual(chances(),['24.03%','17.33%','13.08%']);
      nodes.changeScore.onclick();
      assert.equal(nodes.us.textContent,327);
      assert.equal(nodes.coach.hidden,true);
      nodes.reveal.onclick();
      assert.deepEqual(chances(),['77.74%','69.30%','80.61%']);
      nodes.changeScore.onclick();
      assert.equal(nodes.us.textContent,227);
      nodes.reveal.onclick();
    }
    if(key==='Za'){
      const chances=()=>nodes.feedback.children.slice(1,3).map(x=>x.children[2].textContent);
      assert.deepEqual(chances(),['4.73%','9.43%']);
      nodes.changeScore.onclick();
      assert.equal(nodes.us.textContent,374);
      assert.equal(nodes.coach.hidden,true);
      assert.equal(nodes.pick.textContent,'Choose a play');
      nodes.reveal.onclick();
      assert.deepEqual(chances(),['95.34%','92.67%']);
      nodes.coach.children.at(-1).onclick();
      assert.equal(nodes.us.textContent,374);
      nodes.changeScore.onclick();
      assert.equal(nodes.us.textContent,260);
      nodes.reveal.onclick();
      assert.deepEqual(chances(),['4.73%','9.43%']);
    }
    if(key==='Twins')assert.deepEqual(nodes.feedback.children.slice(1,3).map(x=>x.children[2].textContent),['+1 final','-1 final']);
    if (['One','Luck','Hook','Draw','Zests'].includes(key)) assert.match(nodes.source.textContent,/Lab game against HastyBot/);
    for(const button of nodes.shortcuts.children){
      button.onclick();
      if(key==='Eight'){
        const options=nodes.coach.children.at(-3).children;
        assert.equal(options.length,7);
        const choose=(tile)=>{options.find(x=>x.textContent===tile).onclick();return nodes.coach.children.at(-2).textContent};
        if(button.textContent==='8D XI'){
          assert.match(choose('U'),/They can force a win/);
          assert.match(choose('O ×2'),/You can force a win/);
        }
        if(button.textContent==='I12 OX')assert.match(choose('O ×2'),/They can force a win/);
        if(button.textContent==='A4 XU'){
          assert.match(choose('U'),/win by 3/);
          assert.match(choose('O ×2'),/unresolved/);
        }
      }
      assert.equal(nodes.pick.textContent,button.textContent);
      assert.ok(nodes.board.children.some(el=>el.className.includes('fresh')));
      if(['Ten','K','Edge','Quiet','Knive'].includes(key)){
        const buttons=nodes.coach.children.at(-3).children;
        assert.equal(buttons.length,key==='Ten'||key==='Knive'?7:8);
        for(const d of buttons){
          d.onclick();
          const detail=nodes.coach.children.at(-2).textContent;
          assert.match(detail,/You hold/);
          if(key==='Knive'&&d.textContent==='V ×2')assert.match(detail,/YRIVD/);
          if(key==='Edge'&&d.textContent==='A'&&button.textContent==='N10 HEAPER')assert.match(detail,/FINGERS scores 96/);
          if(key==='Quiet'&&d.textContent==='Q'&&button.textContent==='14A REEN')assert.match(detail,/EPILATES scores 74/);
          if(key==='Ten'&&d.textContent==='T')assert.ok(detail.includes(button.textContent==='14B AJAR'?'lose by 1.':'win by 1.'));
          if(key==='Ten'&&d.textContent==='L ×2')assert.match(detail,/lose by/);
          if(key==='K'&&d.textContent==='A')assert.ok(detail.includes({'N6 MOI':'win by 6.','N2 METRO':'lose by 7.','N6 MOE':'tie.'}[button.textContent]));
        }
      }
      if(key==='One'){
        const buttons=nodes.coach.children.at(-3).children;
        assert.equal(buttons.length,8);
        for(const d of buttons){
          d.onclick();
          const detail=nodes.coach.children.at(-2).textContent;
          assert.match(detail,/You hold/);
          if(button.textContent==='5F EVADiNG')assert.match(detail,/[Ww]in by 1|go out immediately/);
          if(button.textContent==='4F GADSMEN' && d.textContent==='B')assert.match(detail,/V stays stuck/);
          if(button.textContent==='N2 VAG' && 'LR'.includes(d.textContent))assert.match(detail,/lose by 12/);
        }
      }
    }
    nodes.coach.children.at(-1).onclick();
    assert.equal(nodes.coach.hidden,true);
    assert.equal(nodes.pick.textContent,'Choose a play');
    assert.equal(nodes.shortcuts.children.length,0);
  }
}
console.log('36 positions loaded, 36 lessons revealed and reset, both score switches and the bag switch checked');
