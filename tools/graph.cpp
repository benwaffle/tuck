// OSM pbf + SRTM-style DEM -> compact walk/bike graph
#include <osmium/io/pbf_input.hpp>
#include <osmium/handler.hpp>
#include <osmium/visitor.hpp>
#include <unordered_map>
#include <vector>
#include <string>
#include <cstring>
#include <cmath>
#include <fstream>
#include <iostream>
#include <algorithm>
using namespace std;
struct W{vector<int64_t> n;bool rf,rb,walk,bridge,steps;float stress;string name;};
vector<W> ways; unordered_map<int64_t,int> cnt;
static bool is(const char*a,initializer_list<const char*> l){if(!a)return false;for(auto x:l)if(!strcmp(a,x))return true;return false;}
struct H1:osmium::handler::Handler{void way(const osmium::Way&w){
  auto&t=w.tags();const char*h=t["highway"];if(!h||is(t["area"],{"yes"}))return;
  const char*b=t["bicycle"],*f=t["foot"],*a=t["access"];
  bool by=is(b,{"yes","designated","permissive"}),fy=is(f,{"yes","designated","permissive"});
  if(is(h,{"motorway","motorway_link","construction","proposed","raceway","corridor","elevator","platform","bus_guideway","abandoned","razed","planned"}))if(!by)return;
  bool priv=is(a,{"no","private","customers"});
  bool trunk=is(h,{"trunk","trunk_link"});
  bool road=is(h,{"primary","primary_link","secondary","secondary_link","tertiary","tertiary_link","residential","unclassified","living_street","service"});
  bool foot=is(h,{"footway","pedestrian","path","steps","track","cycleway"});
  if(!road&&!foot&&!trunk&&!by)return;
  if(is(h,{"service"})&&is(t["service"],{"parking_aisle","driveway","drive-through"})&&!by&&!fy)return;
  W o;o.steps=is(h,{"steps"});
  o.walk=!(is(f,{"no","private","use_sidepath"})&&!is(f,{"use_sidepath"}))&&(!priv||fy)&&(!trunk||fy)&&!(is(h,{"motorway","motorway_link"}));
  if(is(h,{"cycleway"})&&is(f,{"no"}))o.walk=false;
  bool ride=!is(b,{"no","dismount","private"})&&(!priv||by)&&!o.steps&&(road||by||is(h,{"cycleway","track"})||(is(h,{"path"})));
  bool ow=is(t["oneway"],{"yes","1","true"})||is(t["junction"],{"roundabout"}),rev=is(t["oneway"],{"-1"});
  const char*ob=t["oneway:bicycle"];if(is(ob,{"no"}))ow=rev=false;if(is(ob,{"yes"}))ow=true;
  bool lane=false,opp=false;for(auto k:{"cycleway","cycleway:both","cycleway:left","cycleway:right"}){const char*c=t[k];if(is(c,{"lane","track","buffered_lane","shared_lane","opposite_lane","opposite_track","share_busway"}))lane=true;if(c&&!strncmp(c,"opposite",8))opp=true;}
  if(is(t["cycleway:left:oneway"],{"no","-1"})||is(t["cycleway:right:oneway"],{"no","-1"}))opp=true;
  o.rf=ride&&(!rev||opp);o.rb=ride&&(!ow||opp);
  o.stress=1;if(trunk)o.stress=1.4;else if(is(h,{"primary","primary_link"}))o.stress=lane?1.08:1.25;else if(is(h,{"secondary","secondary_link"}))o.stress=lane?1.04:1.15;else if(is(h,{"tertiary"}))o.stress=lane?1.0:1.06;else if(is(h,{"footway","pedestrian","path"}))o.stress=1.1;else if(!lane&&!is(h,{"cycleway"}))o.stress=1.02;
  if(!o.walk&&!o.rf&&!o.rb)return;
  const char*br=t["bridge"],*tu=t["tunnel"];o.bridge=(br&&strcmp(br,"no"))||(tu&&strcmp(tu,"no"));
  const char*nm=t["name"];o.name=nm?nm:(is(h,{"cycleway"})?"bike path":(is(h,{"footway","path","pedestrian"})?"path":""));
  int k=0,N=w.nodes().size();for(auto&n:w.nodes()){o.n.push_back(n.ref());cnt[n.ref()]+=(k==0||k==N-1)?2:1;k++;}
  ways.push_back(move(o));}};
struct P{double lat,lon;bool sig;};unordered_map<int64_t,P> pos;
struct H2:osmium::handler::Handler{void node(const osmium::Node&n){if(cnt.count(n.id()))pos[n.id()]={n.location().lat(),n.location().lon(),is(n.tags()["highway"],{"traffic_signals"})};}};
vector<int16_t> dem[6];
float elev(double la,double lo){int a=floor(la),b=floor(lo);if(a<40||a>41||b<-75||b>-73)return 0;int i=(a-40)*3+(b+75);double y=(a+1-la)*3600,x=(lo-b)*3600;double s=0;int c=0;
  for(int dy=-1;dy<=1;dy++)for(int dx=-1;dx<=1;dx++){int r=min(3600,max(0,(int)lround(y)+dy)),q=min(3600,max(0,(int)lround(x)+dx));uint16_t v=dem[i][r*3601+q];int16_t e=(v>>8)|(v<<8);if(e>-100){s+=max<int>(e,0);c++;}}return c?s/c:0;}
double dist(P&a,P&b){double k=111320;double dy=(a.lat-b.lat)*k,dx=(a.lon-b.lon)*k*cos(a.lat*M_PI/180);return hypot(dx,dy);}
struct E{int a,b;float len;int bf,bb,w;/*deciseconds*/int g0,g1,name;uint8_t flag;};
// Addresses, named places and businesses, for search. A building's position is midway between two opposite corners.
string clean(const char*s){string o;for(;*s;s++)o+=(*s=='\t'||*s=='\n'||*s=='\r')?' ':*s;return o;}
struct Pl{string line;int64_t a,b;};vector<Pl> pls;unordered_map<int64_t,pair<double,double>> pp;ofstream pf;
string describe(const osmium::TagList&t){const char*hn=t["addr:housenumber"],*st=t["addr:street"],*nm=t["name"],*pl=t["place"];string o;
  if(nm&&is(pl,{"city","borough","town","village","suburb","neighbourhood","quarter","hamlet"}))o+=string("P\t")+pl+"\t"+clean(nm)+"\n";
  else if(nm&&!t["highway"]&&!t["railway"]&&!t["public_transport"])for(auto k:{"amenity","shop","tourism","leisure","office","historic","healthcare","craft","aeroway","man_made","landuse","building"}){const char*x=t[k];if(!x||!strcmp(x,"no")||is(x,{"parking_space","bicycle_parking","bench","waste_basket","residential"}))continue;string kind=!strcmp(x,"yes")?k:x;o+="O\t"+clean(kind.c_str())+"\t"+clean(nm)+(t["iata"]?string(" (")+t["iata"]+")":"")+"\n";break;}
  if(hn&&st)o+="A\t"+clean(hn)+"\t"+clean(st)+"\n";return o;}
// Town limits, as loose segments: a point is inside when a line drawn east from it crosses an odd number of them.
struct Town{string n;map<int64_t,int> ends;int want=0,got=0;double a=99,b=-99;unordered_map<int,vector<array<double,4>>> s;};vector<Town> towns;unordered_map<int64_t,vector<int>> tw;struct Tw{int t;vector<int64_t> n;};vector<Tw> tws;unordered_map<int64_t,pair<double,double>> tn;
struct T1:osmium::handler::Handler{void relation(const osmium::Relation&r){auto&t=r.tags();if(!t["name"]||!is(t["boundary"],{"administrative"})||!is(t["admin_level"],{"7","8"}))return;string n=clean(t["name"]);size_t i=n.find(" of ");if(i!=string::npos&&i<13)n=n.substr(i+4);int want=0;for(auto&m:r.members())if(m.type()==osmium::item_type::way){tw[m.ref()].push_back(towns.size());want++;}towns.emplace_back();towns.back().n=n;towns.back().want=want;}};
struct T2:osmium::handler::Handler{void way(const osmium::Way&w){auto i=tw.find(w.id());if(i==tw.end())return;for(int t:i->second){Tw x{t,{}};for(auto&n:w.nodes()){x.n.push_back(n.ref());tn[n.ref()];}towns[t].got++;towns[t].ends[x.n.front()]++;towns[t].ends[x.n.back()]++;tws.push_back(x);}}};
struct T3:osmium::handler::Handler{void node(const osmium::Node&n){auto i=tn.find(n.id());if(i!=tn.end())i->second={n.location().lat(),n.location().lon()};}};
void loadTowns(string pbf){{osmium::io::Reader r(pbf,osmium::osm_entity_bits::relation);T1 h;osmium::apply(r,h);}{osmium::io::Reader r(pbf,osmium::osm_entity_bits::way);T2 h;osmium::apply(r,h);}{osmium::io::Reader r(pbf,osmium::osm_entity_bits::node);T3 h;osmium::apply(r,h);}
  for(auto&t:towns){for(auto&e:t.ends)if(e.second%2)t.want=-1;if(t.want!=t.got)cerr<<"limits cut off, not used: "<<t.n<<"\n";} // at the edge of the map
  for(auto&x:tws){auto&t=towns[x.t];if(t.want!=t.got)continue;for(size_t i=1;i<x.n.size();i++){auto a=tn[x.n[i-1]],b=tn[x.n[i]];if(!a.first||!b.first)continue;double lo=min(a.first,b.first),hi=max(a.first,b.first);t.a=min(t.a,lo);t.b=max(t.b,hi);for(int k=lo*200;k<=int(hi*200);k++)t.s[k].push_back({a.first,a.second,b.first,b.second});}}}
string townAt(double la,double lo){for(auto&t:towns){if(la<t.a||la>t.b)continue;auto i=t.s.find(int(la*200));if(i==t.s.end())continue;bool in=false;for(auto&s:i->second)if((s[0]>la)!=(s[2]>la)&&lo<s[1]+(la-s[0])/(s[2]-s[0])*(s[3]-s[1]))in=!in;if(in)return t.n;}return "";}
void emit(const string&s,double la,double lo){string town=townAt(la,lo);size_t i=0;while(i<s.size()){size_t j=s.find('\n',i);pf<<s.substr(i,j-i)<<"\t"<<la<<"\t"<<lo<<"\t"<<town<<"\n";i=j+1;}}
struct H3:osmium::handler::Handler{void way(const osmium::Way&w){string s=describe(w.tags());int n=w.nodes().size();if(s.empty()||!n)return;Pl p{s,w.nodes()[0].ref(),w.nodes()[n/2].ref()};pp[p.a];pp[p.b];pls.push_back(p);}};
struct H4:osmium::handler::Handler{void node(const osmium::Node&n){auto i=pp.find(n.id());if(i!=pp.end())i->second={n.location().lat(),n.location().lon()};if(n.tags().empty())return;string s=describe(n.tags());if(!s.empty())emit(s,n.location().lat(),n.location().lon());}};
int places(string pbf,string out){loadTowns(pbf);pf.open(out);pf.precision(7);{osmium::io::Reader r(pbf,osmium::osm_entity_bits::way);H3 h;osmium::apply(r,h);}{osmium::io::Reader r(pbf,osmium::osm_entity_bits::node);H4 h;osmium::apply(r,h);}
  for(auto&p:pls){auto a=pp[p.a],b=pp[p.b];if(!a.first)a=b;if(!b.first)b=a;if(a.first)emit(p.line,(a.first+b.first)/2,(a.second+b.second)/2);}pf.close();return pf?0:1;}
// usage: graph map.osm.pbf dem-dir graph.bin places.tsv
int main(int c,char**v){
  if(c<5){cerr<<"usage: graph map.osm.pbf dem-dir graph.bin places.tsv\n";return 2;}
  if(int e=places(v[1],v[4]))return e;
  string pbf=v[1],demd=v[2],out=v[3];const char*dn[6]={"N40W075","N40W074","N40W073","N41W075","N41W074","N41W073"};
  for(int i=0;i<6;i++){ifstream f(demd+"/"+dn[i]+".hgt",ios::binary);dem[i].resize(3601*3601);f.read((char*)dem[i].data(),3601*3601*2);if(!f)throw runtime_error("dem");}
  {osmium::io::Reader r(pbf,osmium::osm_entity_bits::way);H1 h;osmium::apply(r,h);}
  {osmium::io::Reader r(pbf,osmium::osm_entity_bits::node);H2 h;osmium::apply(r,h);}
  unordered_map<int64_t,int> id;vector<P> N;vector<float> el;vector<char> br;
  auto get=[&](int64_t x){auto[i,n]=id.try_emplace(x,N.size());if(n){auto&p=pos[x];N.push_back(p);el.push_back(elev(p.lat,p.lon));br.push_back(1);}return i->second;};
  vector<E> Es;vector<float> geo;vector<string> names{""};unordered_map<string,int> nid{{"",0}};vector<char> eb;vector<float> st;vector<array<bool,4>> fl;
  for(auto&w:ways){auto[it,nw]=nid.try_emplace(w.name,names.size());if(nw)names.push_back(w.name);
    vector<int64_t> seg;double len=0;
    auto flush=[&]{if(seg.size()>1&&len>0){E e;e.a=get(seg[0]);e.b=get(seg.back());e.len=len;e.g0=geo.size()/2;for(auto x:seg){geo.push_back(pos[x].lat);geo.push_back(pos[x].lon);}e.g1=geo.size()/2;e.name=it->second;e.flag=0;Es.push_back(e);eb.push_back(w.bridge);st.push_back(w.stress);fl.push_back({w.rf,w.rb,w.walk,w.steps});if(!w.bridge)br[e.a]=br[e.b]=0;}};
    for(auto x:w.n){if(!pos.count(x)){flush();seg.clear();len=0;continue;}if(!seg.empty())len+=dist(pos[seg.back()],pos[x]);seg.push_back(x);if(cnt[x]>1&&seg.size()>1){flush();seg={x};len=0;}}
    flush();}
  // bridge/tunnel interior nodes: interpolate elevation from their ends rather than reading the water below
  for(int k=0;k<3000;k++){static vector<float> s,q;s.assign(N.size(),0);q.assign(N.size(),0);for(size_t i=0;i<Es.size();i++)if(eb[i]){auto&e=Es[i];float w=1/max(1.f,e.len);s[e.a]+=el[e.b]*w;q[e.a]+=w;s[e.b]+=el[e.a]*w;q[e.b]+=w;}
    if(k==0){static vector<int> z;z.clear();} for(size_t i=0;i<N.size();i++)if(br[i]&&q[i]>0)el[i]=s[i]/q[i]; if(k>400&&Es.size()>5000000)break;}
  for(size_t i=0;i<Es.size();i++){auto&e=Es[i];float g=(el[e.b]-el[e.a])/max(25.f,e.len);g=max(-.12f,min(.12f,g));
    auto spd=[](float g){return g>0?5.2f/(1+14*g):min(6.7f,5.2f*(1-3*g));};
    e.w=fl[i][2]?max(1.f,10*e.len/(fl[i][3]?.5f:1.3f)):-1;
    auto bt=[&](bool r,float g,int to){int t=r?max(1.f,10*e.len/spd(g)*st[i])+(N[to].sig?80:0):INT32_MAX;int w=e.w>0?e.w:INT32_MAX;return min(t,w)==INT32_MAX?-1:min(t,w);};
    e.bf=bt(fl[i][0],g,e.b);e.bb=bt(fl[i][1],-g,e.a);e.flag=(fl[i][0]?1:0)|(fl[i][1]?2:0)|(st[i]<=1.0?4:0);}
  // keep the largest component
  vector<int> uf(N.size());for(size_t i=0;i<uf.size();i++)uf[i]=i;auto fd=[&](int x){while(uf[x]!=x)x=uf[x]=uf[uf[x]];return x;};for(auto&e:Es)uf[fd(e.a)]=fd(e.b);
  vector<char> mainc;vector<int> sz(N.size());for(size_t i=0;i<N.size();i++)sz[fd(i)]++;int big=max_element(sz.begin(),sz.end())-sz.begin();
  // Join stretches that meet at a point with no other way on: same street, same rules, up to 120 m. Costs stay exact.
  {vector<int> dg(N.size());vector<array<int,2>> ad(N.size(),{-1,-1});for(size_t i=0;i<Es.size();i++)for(int v:{Es[i].a,Es[i].b}){if(dg[v]<2)ad[v][dg[v]]=i;dg[v]++;}
    vector<vector<pair<int,bool>>> pc(Es.size());vector<char> gone(Es.size());vector<pair<int,int>> og(Es.size());for(size_t i=0;i<Es.size();i++){pc[i]={{(int)i,false}};og[i]={Es[i].g0,Es[i].g1};}
    auto turn=[&](int i){auto&e=Es[i];swap(e.a,e.b);swap(e.bf,e.bb);e.flag=(e.flag&4)|((e.flag&1)<<1)|((e.flag&2)>>1);reverse(pc[i].begin(),pc[i].end());for(auto&p:pc[i])p.second=!p.second;};
    for(size_t v=0;v<N.size();v++){if(dg[v]!=2||ad[v][0]==ad[v][1])continue;int i=ad[v][0],j=ad[v][1];if(Es[i].b!=(int)v)turn(i);if(Es[j].a!=(int)v)turn(j);auto&x=Es[i];auto&y=Es[j];
      if(x.a==(int)v||y.b==(int)v||x.a==y.b||x.name!=y.name||x.flag!=y.flag||(x.bf<0)!=(y.bf<0)||(x.bb<0)!=(y.bb<0)||(x.w<0)!=(y.w<0)||x.len+y.len>120)continue;
      if(x.bf>=0)x.bf+=y.bf;if(x.bb>=0)x.bb+=y.bb;if(x.w>=0)x.w+=y.w;x.len+=y.len;x.b=y.b;pc[i].insert(pc[i].end(),pc[j].begin(),pc[j].end());pc[j].clear();gone[j]=1;dg[v]=0;if(dg[y.b]==2)for(int&k:ad[y.b])if(k==j)k=i;}
    vector<int> to(N.size(),-1);vector<P> N2;vector<float> el2,geo2;vector<char> big2;vector<E> E2;auto nn=[&](int v){if(to[v]<0){to[v]=N2.size();N2.push_back(N[v]);el2.push_back(el[v]);big2.push_back(fd(v)==big);}return to[v];};
    for(size_t i=0;i<Es.size();i++){if(gone[i])continue;E e=Es[i];e.a=nn(e.a);e.b=nn(e.b);e.g0=geo2.size()/2;bool first=true;for(auto[p,r]:pc[i]){int n=og[p].second-og[p].first;for(int k=first?0:1;k<n;k++){int q=r?og[p].second-1-k:og[p].first+k;geo2.push_back(geo[2*q]);geo2.push_back(geo[2*q+1]);}first=false;}e.g1=geo2.size()/2;E2.push_back(e);}
    cerr<<"joined "<<N.size()-N2.size()<<" points\n";N.swap(N2);el.swap(el2);geo.swap(geo2);Es.swap(E2);mainc.swap(big2);}
  ofstream f(out,ios::binary);auto wr=[&](auto x){f.write((char*)&x,sizeof x);};
  wr((int)N.size());for(size_t i=0;i<N.size();i++){wr((float)N[i].lat);wr((float)N[i].lon);wr(el[i]);wr((int)mainc[i]);}
  wr((int)Es.size());for(auto&e:Es){wr(e.a);wr(e.b);wr(e.len);wr(e.bf);wr(e.bb);wr(e.w);wr(e.g0);wr(e.g1);wr(e.name);wr((int)e.flag);}
  wr((int)(geo.size()/2));f.write((char*)geo.data(),geo.size()*4);wr((int)names.size());for(auto&s:names){wr((int)s.size());f.write(s.data(),s.size());}
  cerr<<"nodes "<<N.size()<<" edges "<<Es.size()<<" main comp "<<sz[big]<<"\n";}
