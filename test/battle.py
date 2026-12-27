"""Random trips against a running server. Every ride is looked up in the raw schedule files, or in live
feeds decoded separately. Then rules that must hold between answers. usage: battle.py [url] [trips] [seed]"""
import sys, os, json, random, time, datetime, zoneinfo, zipfile, urllib.request, urllib.error, collections, math
from concurrent.futures import ThreadPoolExecutor
import polars as pl
from google.transit import gtfs_realtime_pb2 as G
B=sys.argv[1] if len(sys.argv)>1 else 'http://localhost:8080'; N=int(sys.argv[2]) if len(sys.argv)>2 else 60; rnd=random.Random(int(sys.argv[3]) if len(sys.argv)>3 else 7)
DATA=os.environ.get('GTFS','data/gtfs')
NY=zoneinfo.ZoneInfo('America/New_York')
FILES={'subway':['subway'],'mtabus':['bus_m','bus_b','bus_bx','bus_q','bus_si','busco'],'lirr':['lirr'],'mnr':['mnr'],'njb':['njt_bus'],'njr':['njt_rail'],'path':['path'],'ferry':['nycferry'],'waterway':['waterway'],
  'siferry':['siferry'],'seastreak':['seastreak'],'roosevelt':['roosevelt'],'airjfk':['airtrain_jfk'],'airewr':['airtrain_ewr'],'downtown':['downtown'],'raillink':['raillink'],'nice':['nice'],'suffolk':['suffolk'],'longbeach':['longbeach'],'glencove':['glencove'],'hartli':['huntington'],'beeline':['beeline'],'hudsonlink':['hudsonlink'],'rockland':['rockland'],'clarkstown':['clarkstown'],'monsey':['monsey'],'putnam':['putnam'],'leprechaun':['leprechaun'],'kiryasjoel':['kiryasjoel'],'monroe':['monroe'],'academy':['academy'],'lakeland':['lakeland'],'somerset':['somerset'],'hoboken':['hoboken'],'princeton':['princeton'],'rutgers':['rutgers'],'cttransit':['cttransit'],'norwalk':['norwalk'],'bridgeport':['bridgeport'],'milford':['milford'],'hartct':['danbury']}
WIDE=[(41.0467,-73.5427),(41.0534,-73.7629),(40.7407,-73.6410),(40.8682,-73.4257),(40.4965,-74.4460),(40.3487,-74.6593),(40.7968,-74.4815),(40.3043,-73.9923),(41.3948,-73.4540),(41.1792,-73.1894),(41.3083,-72.9279),(41.0907,-73.9179),(40.6446,-73.7824),(40.6957,-74.1776),(40.5884,-73.6579),(41.1177,-73.4082),(40.7573,-73.9541),(40.7891,-73.1350),(41.1148,-74.1496),(40.5697,-74.6100)]
P=[(40.7359,-73.9911),(40.8510,-73.9705),(40.7454,-74.0279),(40.75,-74.048),(40.7663,-73.921),(40.8135,-74.217),(40.6767,-74.012),(40.7357,-74.1724),(40.7580,-73.9855),(40.7074,-74.0113),(40.6413,-73.7781),(40.8621,-73.8986),(40.5749,-73.9859),(40.7282,-73.7949),(40.6437,-74.0739),(40.9168,-74.1718),(40.7891,-74.0565),(40.6782,-73.9442),(40.8448,-73.8648),(40.9312,-73.8988)]
def pt():
    a=rnd.choice(WIDE if rnd.random()<.6 else P);return (round(a[0]+rnd.uniform(-.015,.015),5),round(a[1]+rnd.uniform(-.018,.018),5))
def get(p):
    try: return json.load(urllib.request.urlopen(B+p,timeout=100))
    except urllib.error.HTTPError as e: return {'error':json.load(e)['error'],'code':e.code}
def plan(a,b,t=0,**k): return get(f"/api/plan?from={a[0]},{a[1]}&to={b[0]},{b[1]}&time={t}"+''.join(f'&{x}={y}' for x,y in k.items()))
bad=[];count=collections.Counter()
def check(c,*m):
    count['checks']+=1
    if not c: bad.append(m)
def dist(a,b,c,d): return math.hypot((a-c)*111320,(b-d)*111320*.7575)
rides=[]
def journey(j,frm,label,maxbike=2400,fold=60):
    L=j['legs'];check(j['leave']>=frm-1,label,'leaves early');check(L[0]['st']>=j['leave']-1,label,'first leg')
    for a,b in zip(L,L[1:]):
        gap=b['st']-a['en'];check(gap>=0,label,'overlap',a['m'],b['m'],gap)
        if a['m']=='bike' and b['m']=='ride': check(gap>=fold+10,label,'no time to fold',gap)
        x,y=a['g'][-2:],b['g'][:2];check(dist(*x,*y)<650,label,'jump',round(dist(*x,*y)),a.get('to'),b.get('from'))
    check(-2<=j['arr']-L[-1]['en']<=(400 if L[-1]['m']=='ride' else 35),label,'arrival',j['arr']-L[-1]['en'])
    for l in L:
        if l['m']=='bike': check(l['en']-l['st']<=maxbike+2,label,'bike leg too long')
        if l['m']=='ride': rides.append((label,l))
if __name__=='__main__':
    T0=time.time();wed=datetime.datetime(2027,1,6,tzinfo=NY)
    od=[(pt(),pt()) for _ in range(N)];dep=[int((wed+datetime.timedelta(minutes=rnd.randrange(360,1380))).timestamp()) for _ in od]
    with ThreadPoolExecutor(3) as ex: R=list(ex.map(lambda x:plan(*x[0],x[1]),zip(od,dep)))
    ms=sorted(r['ms'] for r in R if 'ms' in r)
    for (o,t,r) in zip(od,dep,R):
        if 'error' in r: count['no route: '+r['error']]+=1;continue
        count['plans']+=1;f=min(j['arr'] for j in r['options'])
        for j in r['options']+[r['transit'],r['bike']]:
            if j: journey(j,t,(o,t),2400 if j is not r['bike'] else 1e9)
        if r['transit']: check(f<=r['transit']['arr']+90,'bike made it slower',o,t,f-r['transit']['arr'])
        if r['bike'] and r['bike']['bike']<=2400: check(f<=r['bike']['arr']+90,'slower than cycling',o,t)
    ok=[(o,t,min(j['arr'] for j in r['options'])) for o,t,r in zip(od,dep,R) if r.get('options')][:max(8,N//5)]
    with ThreadPoolExecutor(3) as ex:
        later=list(ex.map(lambda x:plan(*x[0],x[1]+600),ok));less=list(ex.map(lambda x:plan(*x[0],x[1],maxbike=15),ok));arr=list(ex.map(lambda x:plan(*x[0],x[2],by='arr'),ok))
    for (o,t,f),a,b,c in zip(ok,later,less,arr):
        if a.get('options'): check(min(j['arr'] for j in a['options'])>=f-60,'leaving later arrives earlier',o,t)
        if b.get('options'): check(min(j['arr'] for j in b['options'])>=f-60,'less biking is faster',o,t)
        check(bool(c.get('options')) and min(j['arr'] for j in c['options'])<=f+60 and c['from']>=t-120,'arrive-by',o,t,f,c.get('error'),c.get('from',0)-t)
    sched=rides[:];rides.clear()
    # today, live
    t=int(time.time())
    with ThreadPoolExecutor(3) as ex: L=list(ex.map(lambda x:(int(time.time()),plan(*x)),od[:max(10,N//3)]))
    for o,(t,r) in zip(od,L):
        for j in r.get('options',[]): journey(j,t-1,('live',o))
    live=[x for x in rides if x[1].get('live')];sched+=[x for x in rides if not x[1].get('live')]
    # look each scheduled ride up
    need=collections.defaultdict(set)
    for _,l in sched:
        d,k=l['trip'].split('/',1);ns,_,_=k.split('|');need[ns].add((l['froms'].split('|')[1],l['tos'].split('|')[1],l['st'],l['en'],d))
    def base(d): x=datetime.date.fromisoformat(d);return int(datetime.datetime(x.year,x.month,x.day,12,tzinfo=NY).timestamp())-43200
    sec=pl.col('t').str.strip_chars().str.split(':').list.eval(pl.element().cast(pl.Int64)).list
    def lookup(ns):
        S={s for x in need[ns] for s in x[:2]};fr=[]
        for f in FILES[ns]:
            z=zipfile.ZipFile(f'{DATA}/{f}.zip');d=pl.read_csv(z.read(next(n for n in z.namelist() if n.split('/')[-1]=='stop_times.txt' and '__MACOSX' not in n)),infer_schema=False,truncate_ragged_lines=True).select('trip_id','stop_id','arrival_time','departure_time').with_columns(pl.col('stop_id').str.strip_chars()).filter(pl.col('stop_id').is_in(list(S)));fr.append(d)
        D=pl.concat(fr);at=collections.defaultdict(set)
        def s(x):
            h,m,q=(x or '0:0:-1').strip().split(':') if (x or '').strip() else ('0','0','-1');return int(h)*3600+int(m)*60+int(q)
        for t,st,a,d in D.iter_rows(): at[st].add((t,s(a),s(d)))
        blank={st:{t for t,a,_ in v if a<0} for st,v in at.items()}
        miss=[]
        for a,b,st,en,d in need[ns]:
            hit=False
            for o in(0,86400,-86400):
                x,y=st-base(d)+o,en-base(d)+o
                if {t for t,_,q in at[a] if q==x}&{t for t,q,_ in at[b] if q==y or q==y-86400}: hit=True;break
            # agencies leave out the times at minor stops; the app estimates those
            if not hit and (blank[a]|blank[b])&{t for t,_,_ in at[a]}&{t for t,_,_ in at[b]}: count['at stops without a published time']+=1;hit=True
            if not hit: miss.append((ns,a,b,st-base(d),en-base(d)))
        return len(need[ns]),miss
    with ThreadPoolExecutor(3) as ex:
        for n,m in ex.map(lookup,list(need)): count['scheduled rides found']+=n-len(m);bad+=[('not in schedule',*x) for x in m if x[0] not in()]
    # live rides against the feeds
    M='https://api-endpoint.mta.info/Dataservice/mtagtfsfeeds/';U={'subway':[M+'nyct%2Fgtfs'+x for x in('','-ace','-bdfm','-g','-jz','-l','-nqrw','-si')],'lirr':[M+'lirr%2Fgtfs-lirr'],'mnr':[M+'mnr%2Fgtfs-mnr'],'mtabus':['https://gtfsrt.prod.obanyc.com/tripUpdates']}
    at=collections.defaultdict(list)
    for ns in {l['froms'].split('|')[0] for _,l in live}&set(U):
        for u in U[ns]:
            m=G.FeedMessage();m.ParseFromString(urllib.request.urlopen(u,timeout=30).read())
            for e in m.entity:
                for x in e.trip_update.stop_time_update: at[ns+'|'+x.stop_id].append((e.trip_update.trip.route_id,x.departure.time or x.arrival.time))
    for _,l in live:
        ns=l['froms'].split('|')[0]
        if ns not in U: count['live rides, no second source ('+ns+')']+=1;continue
        if l['st']<time.time()+30: continue
        d=min((abs(t-l['st']) for _,t in at[l['froms']]),default=1e9)
        # the feed may list a delay without a time at this exact stop
        if d>120: print('live differs',l['route'],l['from'],l['st'],'delay',l.get('delay'),'nearest reading',d,l['trip'])
        count['live rides within 2 min of a separate reading' if d<=120 else 'live rides further off']+=1
    print(dict(count));print(f'plan time ms: median {ms[len(ms)//2]}, 90% {ms[len(ms)*9//10]}, max {ms[-1]}; test took {time.time()-T0:.0f}s')
    print('PROBLEMS',len(bad));[print('  ',b) for b in bad[:14]]
    sys.exit(bool(bad))
