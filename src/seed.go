package main

import (
	"research-project/src/services"
)

func Seed() {
	if services.UserExists("admin") {
		return
	}
	services.CreateUser("admin", "admin123", "admin", "系统管理员", "admin@university.edu.cn")
	services.CreateUser("zhangsan", "123456", "user", "张三", "zhangsan@university.edu.cn")
	services.CreateUser("lisi", "123456", "user", "李四", "lisi@university.edu.cn")

	services.CreateProject("基于深度学习的医学影像诊断系统研究", "利用深度学习技术对CT、MRI等医学影像进行智能分析，辅助医生进行疾病诊断，提高诊断准确率和效率。", "张明", "计算机科学学院", "进行中", "2025-01-15", "2027-12-31", 850000)
	services.CreateProject("新型纳米材料在太阳能电池中的应用研究", "研究新型钙钛矿纳米材料的制备工艺及其在高效太阳能电池中的应用，探索提高光电转换效率的新途径。", "李华", "材料科学学院", "已结题", "2023-03-01", "2025-06-30", 620000)
	services.CreateProject("城市交通流量预测与优化算法研究", "基于时空图神经网络的城市交通流量预测模型研究，结合强化学习实现交通信号智能优化控制。", "王芳", "信息工程学院", "进行中", "2025-06-01", "2027-05-31", 530000)
	services.CreateProject("基因编辑技术在作物育种中的应用", "利用CRISPR-Cas9基因编辑技术对主要粮食作物进行精准育种，培育抗逆高产新品种。", "陈刚", "生命科学学院", "暂停", "2024-09-01", "2026-08-31", 980000)
	services.CreateProject("人工智能辅助法律文书生成系统", "基于大语言模型的智能法律文书生成与审查系统，支持合同、起诉书等多种文书类型的自动生成与合规检查。", "赵丽", "法学院", "进行中", "2025-04-01", "2027-03-31", 360000)

	services.CreateFund(1, 850000, "收入", "纵向经费", "国家自然科学基金资助", "2025-01-20")
	services.CreateFund(1, 120000, "支出", "设备费", "GPU服务器采购", "2025-03-15")
	services.CreateFund(1, 35000, "支出", "材料费", "实验数据集购买", "2025-04-10")
	services.CreateFund(1, 18000, "支出", "差旅费", "参加CVPR2025国际会议", "2025-06-20")
	services.CreateFund(2, 620000, "收入", "纵向经费", "国家重点研发计划资助", "2023-03-10")
	services.CreateFund(2, 280000, "支出", "设备费", "薄膜沉积设备采购", "2023-05-20")
	services.CreateFund(2, 95000, "支出", "材料费", "化学试剂与耗材", "2024-02-15")
	services.CreateFund(2, 45000, "支出", "劳务费", "研究生助研津贴", "2024-06-30")
	services.CreateFund(3, 530000, "收入", "横向经费", "市交通局委托项目", "2025-06-10")
	services.CreateFund(3, 88000, "支出", "设备费", "交通传感器采购", "2025-07-05")
	services.CreateFund(4, 980000, "收入", "纵向经费", "国家重点研发计划资助", "2024-09-15")
	services.CreateFund(5, 360000, "收入", "横向经费", "某律所委托开发", "2025-04-20")
	services.CreateFund(5, 65000, "支出", "设备费", "云服务器租赁", "2025-05-10")

	services.CreateExperiment(1, "CT影像肺结节检测模型训练", "使用ResNet-50作为骨干网络，在LUNA16数据集上训练肺结节检测模型", "张明", "2025-05-10", "模型在测试集上达到92.3%的检出率，假阳性率3.1%", "已完成")
	services.CreateExperiment(1, "多模态影像融合实验", "融合CT与MRI影像特征，提升诊断准确率", "张明", "2025-08-22", "融合模型较单一模态提升4.7个百分点", "进行中")
	services.CreateExperiment(2, "钙钛矿薄膜制备工艺优化", "通过调控前驱体浓度和退火温度，优化钙钛矿薄膜的结晶质量", "李华", "2023-07-15", "最优工艺条件下薄膜光电转换效率达23.5%", "已完成")
	services.CreateExperiment(2, "稳定性加速老化测试", "对制备的钙钛矿太阳能电池进行85℃/85%RH加速老化测试", "李华", "2024-11-20", "器件在1000小时老化后效率保持率87%", "已完成")
	services.CreateExperiment(3, "交通流量数据采集与预处理", "在市中心10个路口部署传感器，采集为期3个月的交通流量数据", "王芳", "2025-07-01", "已获取约200万条有效交通流量记录", "已完成")
	services.CreateExperiment(3, "时空图神经网络模型训练", "基于采集数据训练STGCN模型进行交通流量预测", "王芳", "2025-09-15", "", "进行中")

	services.CreatePaper(1, "基于多尺度特征融合的肺结节检测方法", "张明,刘洋,王磊", "IEEE Transactions on Medical Imaging", "2025-06-15", "10.1109/TMI.2025.1234567", "已发表")
	services.CreatePaper(1, "Multi-modal Medical Image Analysis via Attention Mechanism", "Zhang Ming, Liu Yang", "Medical Image Analysis", "2025-09-01", "10.1016/j.media.2025.103456", "已发表")
	services.CreatePaper(2, "高效钙钛矿太阳能电池的制备与性能研究", "李华,赵强,孙丽", "材料研究学报", "2024-08-20", "10.3321/j.issn:1005-3093.2024.08.012", "已发表")
	services.CreatePaper(2, "Stability Enhancement of Perovskite Solar Cells via Interface Engineering", "Li Hua, Zhao Qiang", "Advanced Energy Materials", "2025-01-10", "10.1002/aenm.202500123", "已发表")
	services.CreatePaper(3, "基于时空图卷积网络的城市交通流量预测", "王芳,陈伟", "计算机学报", "2025-11-01", "", "投稿中")
	services.CreatePaper(5, "大语言模型在法律文书生成中的应用综述", "赵丽,周敏", "法学研究", "2025-12-01", "", "撰写中")

	services.CreatePatent(1, "一种基于深度学习的医学影像智能诊断系统及方法", "发明专利", "张明,刘洋", "2025-04-10", "CN202510345678.9", "实质审查")
	services.CreatePatent(1, "多模态医学影像融合装置", "实用新型", "张明,王磊", "2025-07-22", "CN202520876543.2", "已授权")
	services.CreatePatent(2, "一种高效钙钛矿太阳能电池的制备方法", "发明专利", "李华,赵强", "2024-05-15", "CN202410567890.1", "已授权")
	services.CreatePatent(3, "城市交通流量智能预测系统", "发明专利", "王芳,陈伟", "2025-08-30", "CN202510901234.5", "申请中")
	services.CreatePatent(5, "法律文书智能生成与审查系统", "发明专利", "赵丽,周敏", "2025-10-15", "CN202511012345.6", "申请中")

	services.CreateCooperation(1, "华为技术有限公司", "李总监", "13800138001", "技术研发", "2025-03-01", "2027-02-28", "联合开发医学影像AI诊断平台，华为提供算力支持", "合作中")
	services.CreateCooperation(2, "隆基绿能科技股份有限公司", "王经理", "13900139002", "技术转化", "2023-06-01", "2025-05-31", "钙钛矿太阳能电池技术成果转化与产业化", "已完成")
	services.CreateCooperation(3, "高德软件有限公司", "张主管", "13700137003", "数据共享", "2025-07-01", "2027-06-30", "交通流量数据共享与算法验证合作", "合作中")
	services.CreateCooperation(5, "北京某律师事务所", "刘主任", "13600136004", "委托开发", "2025-05-01", "2027-04-30", "法律文书智能生成系统定制开发", "合作中")
	services.CreateCooperation(4, "先正达集团股份有限公司", "赵经理", "13500135005", "联合研发", "2024-10-01", "2026-09-30", "基因编辑作物品种联合研发与田间试验", "暂停")
}
